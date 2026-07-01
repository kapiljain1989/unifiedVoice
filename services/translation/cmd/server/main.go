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

	pkgconfig "github.com/unifiedvoice/pkg/config"
	"github.com/unifiedvoice/pkg/database"
	"github.com/unifiedvoice/pkg/health"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/translation/internal/consumer"
	"github.com/unifiedvoice/services/translation/internal/repository"
	"github.com/unifiedvoice/services/translation/internal/service"
)

type Config struct {
	Server struct {
		Port int `mapstructure:"port"`
	} `mapstructure:"server"`
	Obs      observability.Config `mapstructure:"obs"`
	Database database.Config      `mapstructure:"database"`
	Kafka    consumer.Config      `mapstructure:"kafka"`
	Provider struct {
		Type string `mapstructure:"type"`
	} `mapstructure:"provider"`
}

func main() {
	configPath := os.Getenv("TRANSLATION_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/translation/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("TRANSLATION", configPath)

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8089
	}

	cfg.Obs.ServiceName = "translation"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting translation service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize database
	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		logger.Fatal("failed to create database pool", zap.Error(err))
	}
	defer pool.Close()

	// Run migrations
	migrationsDir := "services/translation/migrations/translation"
	if err := database.Migrate(cfg.Database.DSN(), migrationsDir); err != nil {
		logger.Fatal("failed to run migrations", zap.Error(err))
	}

	// DI
	var provider service.TranslationProvider
	switch cfg.Provider.Type {
	case "stub":
		provider = service.NewStubProvider()
	default:
		provider = service.NewStubProvider()
	}

	translationRepo := repository.NewPostgresTranslationRepo(pool)
	translationSvc := service.NewTranslationService(provider, translationRepo)

	// Kafka consumer
	cons := consumer.New(cfg.Kafka, translationSvc)
	go func() {
		if err := cons.Run(ctx); err != nil {
			logger.Error("consumer error", zap.Error(err))
		}
	}()
	defer cons.Close()

	// Health HTTP server
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(httputil.SecurityHeadersMiddleware())
	metrics := observability.NewStandardMetrics("translation")
	router.Use(observability.MetricsMiddleware(metrics))
	observability.RegisterMetricsHandler(router)

	healthRegistry := health.NewRegistry()
	healthRegistry.Register(health.KafkaChecker(cfg.Kafka.Brokers))
	health.GinHandler(router, healthRegistry)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	go func() {
		logger.Info("translation service listening", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down translation service")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}

	logger.Info("translation service stopped")
}
