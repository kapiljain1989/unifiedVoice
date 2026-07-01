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
	"github.com/unifiedvoice/pkg/grpcutil"
	"github.com/unifiedvoice/pkg/health"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	storagev1 "github.com/unifiedvoice/proto/gen/storage/v1"
	"github.com/unifiedvoice/services/ingestion/internal/consumer"
	"github.com/unifiedvoice/services/ingestion/internal/handler"
	"github.com/unifiedvoice/services/ingestion/internal/repository"
	"github.com/unifiedvoice/services/ingestion/internal/service"
)

type Config struct {
	Server struct {
		Port int    `mapstructure:"port"`
		Mode string `mapstructure:"mode"`
	} `mapstructure:"server"`
	Database database.Config      `mapstructure:"database"`
	Obs      observability.Config `mapstructure:"obs"`
	Storage  struct {
		GRPCAddr string `mapstructure:"grpc_addr"`
	} `mapstructure:"storage"`
	Redis         cache.Config         `mapstructure:"redis"`
	Kafka         kafka.ProducerConfig `mapstructure:"kafka"`
	KafkaConsumer consumer.Config      `mapstructure:"kafka_consumer"`
	JWT           struct {
		PublicKeyPath string `mapstructure:"public_key_path"`
		Issuer        string `mapstructure:"issuer"`
		Audience      string `mapstructure:"audience"`
	} `mapstructure:"jwt"`
	Bucket    string `mapstructure:"bucket"`
	Retention struct {
		JobDataTTLDays  int    `mapstructure:"job_data_ttl_days"`
		CleanupInterval string `mapstructure:"cleanup_interval"`
	} `mapstructure:"retention"`
	Billing struct {
		URL string `mapstructure:"url"`
	} `mapstructure:"billing"`
}

func main() {
	configPath := os.Getenv("INGESTION_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/ingestion/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("INGESTION", configPath)

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8082
	}
	if cfg.Bucket == "" {
		cfg.Bucket = "audio-raw"
	}

	cfg.Obs.ServiceName = "ingestion"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting ingestion service")

	ctx := context.Background()

	// Database
	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	migrationsPath := os.Getenv("INGESTION_MIGRATIONS_PATH")
	if migrationsPath == "" {
		migrationsPath = "migrations/ingestion"
	}
	if err := database.Migrate(cfg.Database.DSN(), migrationsPath); err != nil {
		logger.Warn("migration note", zap.Error(err))
	}

	// Storage gRPC client
	storageConn, err := grpcutil.DialService(cfg.Storage.GRPCAddr)
	if err != nil {
		logger.Fatal("failed to connect to storage service", zap.Error(err))
	}
	defer storageConn.Close()
	storageClient := storagev1.NewStorageServiceClient(storageConn)

	// Kafka producer
	producer := kafka.NewProducer(cfg.Kafka)
	defer producer.Close()

	// JWT validator for auth middleware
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

	// Dependency injection
	jobRepo := repository.NewPostgresJobRepo(pool)
	uploader := service.NewGRPCFileUploader(storageClient)
	publisher := service.NewKafkaEventPublisher(producer)
	var ingestionOpts []service.Option
	if cfg.Billing.URL != "" {
		ingestionOpts = append(ingestionOpts, service.WithQuotaChecker(service.NewHTTPQuotaChecker(cfg.Billing.URL)))
	}
	ingestionSvc := service.NewIngestionService(jobRepo, uploader, publisher, cfg.Bucket, ingestionOpts...)

	httpHandler := handler.NewHTTPHandler(ingestionSvc)

	// Rate limiting
	redisCache := cache.New(cfg.Redis)
	defer redisCache.Close()
	rateLimiter := httputil.RateLimitMiddleware(redisCache, 60, time.Minute)

	// Lifecycle consumer (syncs pipeline status back to jobs table)
	consumerCtx, consumerCancel := context.WithCancel(context.Background())
	if cfg.KafkaConsumer.LifecycleTopic != "" {
		lifecycleConsumer := consumer.New(cfg.KafkaConsumer, jobRepo)
		go func() {
			if err := lifecycleConsumer.Run(consumerCtx); err != nil {
				logger.Error("lifecycle consumer error", zap.Error(err))
			}
		}()
		defer lifecycleConsumer.Close()
	}
	defer consumerCancel()

	// Retention service (data cleanup for SOC 2 compliance)
	retentionCfg := service.DefaultRetentionConfig()
	if cfg.Retention.JobDataTTLDays > 0 {
		retentionCfg.JobDataTTL = time.Duration(cfg.Retention.JobDataTTLDays) * 24 * time.Hour
	}
	if cfg.Retention.CleanupInterval != "" {
		if d, err := time.ParseDuration(cfg.Retention.CleanupInterval); err == nil {
			retentionCfg.CleanupInterval = d
		}
	}
	retentionSvc := service.NewRetentionService(pool, retentionCfg, logger)
	retentionCtx, retentionCancel := context.WithCancel(context.Background())
	go retentionSvc.Start(retentionCtx)
	defer retentionCancel()

	// Health checks
	healthRegistry := health.NewRegistry()
	healthRegistry.Register(health.PostgresChecker(pool))

	// Gin router
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(httputil.SecurityHeadersMiddleware())
	metrics := observability.NewStandardMetrics("ingestion")
	router.Use(observability.MetricsMiddleware(metrics))
	observability.RegisterMetricsHandler(router)

	health.GinHandler(router, healthRegistry)
	httpHandler.RegisterRoutes(router, jwtValidator, rateLimiter)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 120 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("ingestion service listening", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down ingestion service")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}

	logger.Info("ingestion service stopped")
}
