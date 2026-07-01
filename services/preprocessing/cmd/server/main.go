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
	"github.com/unifiedvoice/services/preprocessing/internal/consumer"
	"github.com/unifiedvoice/services/preprocessing/internal/service"
)

type Config struct {
	Server struct {
		Port int `mapstructure:"port"`
	} `mapstructure:"server"`
	Obs     observability.Config `mapstructure:"obs"`
	Storage struct {
		GRPCAddr string `mapstructure:"grpc_addr"`
	} `mapstructure:"storage"`
	Kafka consumer.Config `mapstructure:"kafka"`
}

func main() {
	configPath := os.Getenv("PREPROCESSING_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/preprocessing/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("PREPROCESSING", configPath)

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8084
	}

	cfg.Obs.ServiceName = "preprocessing"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting preprocessing service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	storageConn, err := grpcutil.DialService(cfg.Storage.GRPCAddr)
	if err != nil {
		logger.Fatal("failed to connect to storage service", zap.Error(err))
	}
	defer storageConn.Close()
	storageClient := storagev1.NewStorageServiceClient(storageConn)

	// DI
	transcoder := service.NewFFmpegTranscoder()
	storage := service.NewGRPCStorageClient(storageClient)
	preprocessingSvc := service.NewPreprocessingService(transcoder, storage)

	// Kafka consumer
	cons := consumer.New(cfg.Kafka, preprocessingSvc)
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
	metrics := observability.NewStandardMetrics("preprocessing")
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
		logger.Info("preprocessing service listening", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down preprocessing service")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}

	logger.Info("preprocessing service stopped")
}
