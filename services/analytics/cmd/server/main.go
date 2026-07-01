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

	"github.com/unifiedvoice/pkg/auth"
	pkgconfig "github.com/unifiedvoice/pkg/config"
	"github.com/unifiedvoice/pkg/database"
	"github.com/unifiedvoice/pkg/health"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/analytics/internal/consumer"
	"github.com/unifiedvoice/services/analytics/internal/handler"
	"github.com/unifiedvoice/services/analytics/internal/repository"
	"github.com/unifiedvoice/services/analytics/internal/service"
)

type Config struct {
	Server struct {
		Port int `mapstructure:"port"`
	} `mapstructure:"server"`
	Obs           observability.Config `mapstructure:"obs"`
	Database      database.Config      `mapstructure:"database"`
	KafkaConsumer consumer.Config      `mapstructure:"kafka_consumer"`
	Auth          struct {
		JWTPublicKeyPath string `mapstructure:"jwt_public_key_path"`
	} `mapstructure:"auth"`
}

func main() {
	configPath := os.Getenv("ANALYTICS_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/analytics/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("ANALYTICS", configPath)

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8093
	}

	cfg.Obs.ServiceName = "analytics"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting analytics service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	logger.Info("database connected", zap.String("database", cfg.Database.Database))

	migrationsPath := os.Getenv("ANALYTICS_MIGRATIONS_PATH")
	if migrationsPath == "" {
		migrationsPath = "migrations/analytics"
	}
	if err := database.Migrate(cfg.Database.DSN(), migrationsPath); err != nil {
		logger.Warn("migration note", zap.Error(err))
	}

	publicKeyData, err := os.ReadFile(cfg.Auth.JWTPublicKeyPath)
	if err != nil {
		logger.Fatal("failed to read JWT public key", zap.Error(err))
	}

	publicKey, err := auth.LoadRSAPublicKey(publicKeyData)
	if err != nil {
		logger.Fatal("failed to parse JWT public key", zap.Error(err))
	}

	jwtValidator := auth.NewLocalJWTValidator(publicKey, "unifiedvoice", "unifiedvoice-api")

	eventRepo := repository.NewPostgresEventRepository(pool, logger)
	pipelineRepo := repository.NewPostgresPipelineStatsRepository(pool, logger)
	stepRepo := repository.NewPostgresStepStatsRepository(pool, logger)

	analyticsSvc := service.NewAnalyticsService(eventRepo, pipelineRepo, stepRepo, logger)

	cons := consumer.New(cfg.KafkaConsumer, analyticsSvc)
	go func() {
		if err := cons.Run(ctx); err != nil {
			logger.Error("consumer error", zap.Error(err))
		}
	}()
	defer cons.Close()

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(httputil.SecurityHeadersMiddleware())
	metrics := observability.NewStandardMetrics("analytics")
	router.Use(observability.MetricsMiddleware(metrics))
	observability.RegisterMetricsHandler(router)

	healthRegistry := health.NewRegistry()
	healthRegistry.Register(health.KafkaChecker(cfg.KafkaConsumer.Brokers))
	health.GinHandler(router, healthRegistry)

	httpHandler := handler.NewHTTPHandler(analyticsSvc)
	httpHandler.RegisterRoutes(router, jwtValidator)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	go func() {
		logger.Info("analytics service listening", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down analytics service")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}

	logger.Info("analytics service stopped")
}
