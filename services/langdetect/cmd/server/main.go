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
	"github.com/unifiedvoice/pkg/grpcutil"
	"github.com/unifiedvoice/pkg/health"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/pkg/observability"
	storagev1 "github.com/unifiedvoice/proto/gen/storage/v1"
	"github.com/unifiedvoice/services/langdetect/internal/consumer"
	"github.com/unifiedvoice/services/langdetect/internal/service"
)

type Config struct {
	Server struct {
		Port int `mapstructure:"port"`
	} `mapstructure:"server"`
	Obs     observability.Config `mapstructure:"obs"`
	Storage struct {
		GRPCAddr string `mapstructure:"grpc_addr"`
	} `mapstructure:"storage"`
	Whisper struct {
		BaseURL string `mapstructure:"base_url"`
		Model   string `mapstructure:"model"`
	} `mapstructure:"whisper"`
	Kafka consumer.Config `mapstructure:"kafka"`
}

func main() {
	configPath := os.Getenv("LANGDETECT_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/langdetect/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("LANGDETECT", configPath)

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8087
	}

	cfg.Obs.ServiceName = "langdetect"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting langdetect service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Connect to storage service
	storageConn, err := grpcutil.DialService(cfg.Storage.GRPCAddr)
	if err != nil {
		logger.Fatal("failed to connect to storage service", zap.Error(err))
	}
	defer storageConn.Close()
	storageClient := storagev1.NewStorageServiceClient(storageConn)

	// DI: Create service dependencies
	storageAdapter := service.NewGRPCStorageClient(storageClient)
	whisperProvider := service.NewWhisperProvider(cfg.Whisper.BaseURL, cfg.Whisper.Model, storageAdapter)
	langDetectSvc := service.NewLangDetectService(whisperProvider, storageAdapter)

	// Create Kafka consumer
	cons := consumer.New(cfg.Kafka, langDetectSvc)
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
	metrics := observability.NewStandardMetrics("langdetect")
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
		logger.Info("langdetect service listening", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down langdetect service")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}

	logger.Info("langdetect service stopped")
}
