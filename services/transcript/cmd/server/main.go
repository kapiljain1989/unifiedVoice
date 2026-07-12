package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	pkgauth "github.com/unifiedvoice/pkg/auth"
	"github.com/unifiedvoice/pkg/cache"
	pkgconfig "github.com/unifiedvoice/pkg/config"
	"github.com/unifiedvoice/pkg/database"
	"github.com/unifiedvoice/pkg/health"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/transcript/internal/consumer"
	"github.com/unifiedvoice/services/transcript/internal/handler"
	"github.com/unifiedvoice/services/transcript/internal/repository"
	"github.com/unifiedvoice/services/transcript/internal/service"
)

type Config struct {
	Server struct {
		Port int    `mapstructure:"port"`
		Mode string `mapstructure:"mode"`
	} `mapstructure:"server"`
	Database database.Config      `mapstructure:"database"`
	Obs      observability.Config `mapstructure:"obs"`
	Redis    cache.Config         `mapstructure:"redis"`
	Kafka    consumer.Config      `mapstructure:"kafka"`
	JWT      struct {
		PublicKeyPath string `mapstructure:"public_key_path"`
		Issuer        string `mapstructure:"issuer"`
		Audience      string `mapstructure:"audience"`
	} `mapstructure:"jwt"`
}

func main() {
	configPath := os.Getenv("TRANSCRIPT_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/transcript/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("TRANSCRIPT", configPath)

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8086
	}

	cfg.Obs.ServiceName = "transcript"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting transcript service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	migrationsPath := os.Getenv("TRANSCRIPT_MIGRATIONS_PATH")
	if migrationsPath == "" {
		migrationsPath = "migrations/transcript"
	}
	if err := database.Migrate(cfg.Database.DSN(), migrationsPath); err != nil {
		logger.Warn("migration note", zap.Error(err))
	}

	publicKeyPath := cfg.JWT.PublicKeyPath
	if publicKeyPath == "" {
		publicKeyPath = ".keys/jwt-public.pem"
	}
	publicKeyData, err := os.ReadFile(publicKeyPath)
	if err != nil {
		logger.Fatal("failed to read JWT public key", zap.Error(err))
	}
	publicKey, err := pkgauth.LoadRSAPublicKey(publicKeyData)
	if err != nil {
		logger.Fatal("failed to parse JWT public key", zap.Error(err))
	}
	issuer := cfg.JWT.Issuer
	if issuer == "" {
		issuer = "unifiedvoice"
	}
	audience := cfg.JWT.Audience
	if audience == "" {
		audience = "unifiedvoice-api"
	}
	jwtValidator := pkgauth.NewLocalJWTValidator(publicKey, issuer, audience)

	repo := repository.NewPostgresTranscriptRepo(pool)
	transcriptSvc := service.NewTranscriptService(repo)

	cons := consumer.New(cfg.Kafka, transcriptSvc)
	go func() {
		if err := cons.Run(ctx); err != nil {
			logger.Error("consumer error", zap.Error(err))
		}
	}()
	defer cons.Close()

	if cfg.Kafka.DiarizationCompletedTopic != "" {
		diarizationCons := consumer.NewDiarizationConsumer(cfg.Kafka, transcriptSvc)
		go func() {
			if err := diarizationCons.Run(ctx); err != nil {
				logger.Error("diarization consumer error", zap.Error(err))
			}
		}()
		defer diarizationCons.Close()
		logger.Info("diarization consumer started", zap.String("topic", cfg.Kafka.DiarizationCompletedTopic))
	}

	httpHandler := handler.NewHTTPHandler(transcriptSvc)

	// Rate limiting
	redisCache := cache.New(cfg.Redis)
	defer redisCache.Close()
	rateLimiter := httputil.RateLimitMiddleware(redisCache, 60, time.Minute)

	healthRegistry := health.NewRegistry()
	healthRegistry.Register(health.PostgresChecker(pool))

	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(httputil.SecurityHeadersMiddleware())
	metrics := observability.NewStandardMetrics("transcript")
	router.Use(observability.MetricsMiddleware(metrics))
	observability.RegisterMetricsHandler(router)

	health.GinHandler(router, healthRegistry)
	httpHandler.RegisterRoutes(router, jwtValidator, rateLimiter)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("transcript service listening", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down transcript service")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}

	logger.Info("transcript service stopped")
}
