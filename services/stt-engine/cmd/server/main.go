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
	"github.com/unifiedvoice/pkg/featureflag"
	"github.com/unifiedvoice/pkg/grpcutil"
	"github.com/unifiedvoice/pkg/health"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/pkg/observability"
	storagev1 "github.com/unifiedvoice/proto/gen/storage/v1"
	"github.com/unifiedvoice/services/stt-engine/internal/consumer"
	"github.com/unifiedvoice/services/stt-engine/internal/service"
)

type Config struct {
	Server struct {
		Port int `mapstructure:"port"`
	} `mapstructure:"server"`
	Obs     observability.Config `mapstructure:"obs"`
	Storage struct {
		GRPCAddr string `mapstructure:"grpc_addr"`
	} `mapstructure:"storage"`
	Kafka           consumer.Config              `mapstructure:"kafka"`
	OpenAI          service.OpenAIConfig         `mapstructure:"openai"`
	IndicConformer  service.IndicConformerConfig  `mapstructure:"indic_conformer"`
	FeatureFlag     featureflag.Config            `mapstructure:"feature_flag"`
	Provider struct {
		Type string `mapstructure:"type"`
	} `mapstructure:"provider"`
}

func main() {
	configPath := os.Getenv("STT_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/stt-engine/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("STT", configPath)

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8085
	}

	if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		cfg.OpenAI.APIKey = apiKey
	}

	cfg.Obs.ServiceName = "stt-engine"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting stt-engine service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	storageConn, err := grpcutil.DialService(cfg.Storage.GRPCAddr)
	if err != nil {
		logger.Fatal("failed to connect to storage service", zap.Error(err))
	}
	defer storageConn.Close()
	storageClient := storagev1.NewStorageServiceClient(storageConn)

	storage := service.NewGRPCStorageClient(storageClient)

	var providers []service.STTProvider
	agentEngineURL := os.Getenv("AGENT_ENGINE_URL")
	if agentEngineURL != "" {
		providers = append(providers, service.NewAgentEngineProvider(agentEngineURL))
		logger.Info("STT using agent-engine", zap.String("url", agentEngineURL))
	} else {
		switch cfg.Provider.Type {
		case "indic-conformer":
			providers = append(providers, service.NewIndicConformerProvider(cfg.IndicConformer))
			logger.Info("STT using Indic Conformer provider", zap.String("url", cfg.IndicConformer.BaseURL))
		default:
			providers = append(providers, service.NewOpenAIProvider(cfg.OpenAI))
			logger.Info("STT using direct OpenAI provider")
		}
	}
	sttSvc := service.NewSTTService(providers, storage)

	flagClient := featureflag.NewClient(cfg.FeatureFlag, logger)
	manager := featureflag.NewConsumerManager(flagClient, func() featureflag.ManagedConsumer {
		return consumer.New(cfg.Kafka, sttSvc)
	}, logger)
	go func() {
		if err := manager.Start(ctx); err != nil {
			logger.Error("consumer manager error", zap.Error(err))
		}
	}()

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(httputil.SecurityHeadersMiddleware())
	metrics := observability.NewStandardMetrics("stt-engine")
	router.Use(observability.MetricsMiddleware(metrics))
	observability.RegisterMetricsHandler(router)

	healthRegistry := health.NewRegistry()
	if !cfg.Kafka.Disabled {
		healthRegistry.Register(health.KafkaChecker(cfg.Kafka.Brokers))
	}
	healthRegistry.Register(featureflag.ConsumerManagerChecker(manager, flagClient))
	health.GinHandler(router, healthRegistry)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 600 * time.Second,
	}

	go func() {
		logger.Info("stt-engine service listening", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down stt-engine service")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}

	logger.Info("stt-engine service stopped")
}
