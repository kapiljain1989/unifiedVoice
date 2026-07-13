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
	"github.com/unifiedvoice/pkg/featureflag"
	"github.com/unifiedvoice/pkg/grpcutil"
	"github.com/unifiedvoice/pkg/health"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/pkg/observability"
	storagev1 "github.com/unifiedvoice/proto/gen/storage/v1"
	"github.com/unifiedvoice/services/diarization/internal/consumer"
	"github.com/unifiedvoice/services/diarization/internal/repository"
	"github.com/unifiedvoice/services/diarization/internal/service"
)

type Config struct {
	Server struct {
		Port int `mapstructure:"port"`
	} `mapstructure:"server"`
	Obs          observability.Config `mapstructure:"obs"`
	Database     database.Config      `mapstructure:"database"`
	CredentialDB database.Config      `mapstructure:"credential_db"`
	Kafka        consumer.Config      `mapstructure:"kafka"`
	Storage      struct {
		GRPCAddr string `mapstructure:"grpc_addr"`
	} `mapstructure:"storage"`
	Provider struct {
		Type    string `mapstructure:"type"`
		BaseURL string `mapstructure:"base_url"`
	} `mapstructure:"provider"`
	FeatureFlag featureflag.Config `mapstructure:"feature_flag"`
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

	// Storage client for downloading audio
	var storage service.StorageClient
	storageAddr := cfg.Storage.GRPCAddr
	if envAddr := os.Getenv("STORAGE_GRPC_ADDR"); envAddr != "" {
		storageAddr = envAddr
	}
	if storageAddr != "" {
		storageConn, err := grpcutil.DialService(storageAddr)
		if err != nil {
			logger.Fatal("failed to connect to storage service", zap.Error(err))
		}
		defer storageConn.Close()
		storageGRPC := storagev1.NewStorageServiceClient(storageConn)
		storage = service.NewGRPCStorageClient(storageGRPC)
		logger.Info("storage client connected", zap.String("addr", storageAddr))
	}

	var provider service.DiarizationProvider
	switch cfg.Provider.Type {
	case "pyannote":
		baseURL := cfg.Provider.BaseURL
		if baseURL == "" {
			baseURL = "http://localhost:8089"
		}
		provider = service.NewPyannoteProvider(baseURL)
		logger.Info("using pyannote diarization provider", zap.String("url", baseURL))
	default:
		provider = service.NewStubProvider()
		logger.Info("using stub diarization provider")
	}

	var diarizationSvc *service.DiarizationServiceImpl
	if cfg.CredentialDB.Host != "" {
		credPool, credErr := database.NewPool(ctx, cfg.CredentialDB)
		if credErr != nil {
			logger.Warn("credential DB not available, using static provider config", zap.Error(credErr))
			diarizationSvc = service.NewDiarizationService(provider, repo, storage)
		} else {
			defer credPool.Close()
			var encKey []byte
			if encKeyPath := os.Getenv("ENCRYPTION_KEY_PATH"); encKeyPath != "" {
				encKey, _ = os.ReadFile(encKeyPath)
			}
			if len(encKey) >= 32 {
				credResolver := service.NewCredentialResolver(credPool, encKey[:32], logger)
				diarizationSvc = service.NewDiarizationServiceWithCredentials(provider, repo, storage, credResolver)
				logger.Info("credential resolver initialized for dynamic diarization provider routing")
			} else {
				diarizationSvc = service.NewDiarizationService(provider, repo, storage)
			}
		}
	} else {
		diarizationSvc = service.NewDiarizationService(provider, repo, storage)
	}

	flagClient := featureflag.NewClient(cfg.FeatureFlag, logger)
	manager := featureflag.NewConsumerManager(flagClient, func() featureflag.ManagedConsumer {
		return consumer.New(cfg.Kafka, diarizationSvc)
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
	metrics := observability.NewStandardMetrics("diarization")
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
