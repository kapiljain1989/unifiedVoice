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
	"github.com/unifiedvoice/services/diarization/internal/consumer"
	"github.com/unifiedvoice/services/diarization/internal/repository"
	"github.com/unifiedvoice/services/diarization/internal/service"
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
	configPath := os.Getenv("DIARIZATION_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/diarization/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("DIARIZATION", configPath)

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8088
	}

	cfg.Obs.ServiceName = "diarization"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting diarization service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	if err := database.Migrate(cfg.Database.DSN(), "services/diarization/migrations"); err != nil {
		logger.Fatal("failed to run migrations", zap.Error(err))
	}

	repo := repository.NewPostgresDiarizationRepository(pool)

	var provider service.DiarizationProvider
	if cfg.Provider.Type == "stub" {
		provider = service.NewStubProvider()
	} else {
		logger.Fatal("unsupported provider type", zap.String("type", cfg.Provider.Type))
	}

	diarizationSvc := service.NewDiarizationService(provider, repo)

	cons := consumer.New(cfg.Kafka, diarizationSvc)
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
	metrics := observability.NewStandardMetrics("diarization")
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
		logger.Info("diarization service listening", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down diarization service")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}

	logger.Info("diarization service stopped")
}
