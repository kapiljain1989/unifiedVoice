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
	"github.com/unifiedvoice/services/orchestrator/internal/agent"
	"github.com/unifiedvoice/services/orchestrator/internal/consumer"
	"github.com/unifiedvoice/services/orchestrator/internal/handler"
	"github.com/unifiedvoice/services/orchestrator/internal/repository"
	"github.com/unifiedvoice/services/orchestrator/internal/service"
)

type Config struct {
	Server struct {
		Port int    `mapstructure:"port"`
		Mode string `mapstructure:"mode"`
	} `mapstructure:"server"`
	Database database.Config     `mapstructure:"database"`
	Obs      observability.Config `mapstructure:"obs"`
	Redis    cache.Config         `mapstructure:"redis"`
	Kafka    consumer.Config     `mapstructure:"kafka"`
	JWT      struct {
		PublicKeyPath string `mapstructure:"public_key_path"`
		Issuer        string `mapstructure:"issuer"`
		Audience      string `mapstructure:"audience"`
	} `mapstructure:"jwt"`
}

func main() {
	configPath := os.Getenv("ORCHESTRATOR_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/orchestrator/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("ORCHESTRATOR", configPath)

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8083
	}

	cfg.Obs.ServiceName = "orchestrator"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting orchestrator service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	migrationsPath := os.Getenv("ORCHESTRATOR_MIGRATIONS_PATH")
	if migrationsPath == "" {
		migrationsPath = "migrations/orchestrator"
	}
	if err := database.Migrate(cfg.Database.DSN(), migrationsPath); err != nil {
		logger.Warn("migration note", zap.Error(err))
	}

	// JWT validator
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

	// DI
	repo := repository.NewPostgresPipelineRepo(pool)
	dispatcher, err := service.NewKafkaDispatcher(cfg.Kafka.Brokers)
	if err != nil {
		logger.Fatal("failed to create dispatcher", zap.Error(err))
	}
	defer dispatcher.Close()

	agents := agent.NewAgentManager()
	orchSvc := service.NewOrchestratorService(repo, dispatcher, dispatcher, agents)

	// Step reaper (auto-timeout stale steps)
	reaper := service.NewStepReaper(repo, orchSvc, 15*time.Second)
	go reaper.Run(ctx)

	// Kafka consumers
	consumers := consumer.New(cfg.Kafka, orchSvc)
	go func() {
		if err := consumers.Run(ctx); err != nil {
			logger.Error("consumer error", zap.Error(err))
		}
	}()
	defer consumers.Close()

	// HTTP
	httpHandler := handler.NewHTTPHandler(orchSvc)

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
	metrics := observability.NewStandardMetrics("orchestrator")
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
		logger.Info("orchestrator service listening", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down orchestrator service")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}

	logger.Info("orchestrator service stopped")
}
