package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"google.golang.org/grpc"

	"github.com/unifiedvoice/pkg/auth"
	pkgconfig "github.com/unifiedvoice/pkg/config"
	"github.com/unifiedvoice/pkg/database"
	"github.com/unifiedvoice/pkg/grpcutil"
	"github.com/unifiedvoice/pkg/health"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/pkg/observability"
	storagev1 "github.com/unifiedvoice/proto/gen/storage/v1"
	"github.com/unifiedvoice/services/tts/internal/consumer"
	"github.com/unifiedvoice/services/tts/internal/handler"
	"github.com/unifiedvoice/services/tts/internal/provider"
	"github.com/unifiedvoice/services/tts/internal/repository"
	"github.com/unifiedvoice/services/tts/internal/service"
)

type Config struct {
	Server struct {
		Port     int `mapstructure:"port"`
		GRPCPort int `mapstructure:"grpc_port"`
	} `mapstructure:"server"`
	Obs          observability.Config `mapstructure:"obs"`
	Database     database.Config      `mapstructure:"database"`
	CredentialDB database.Config      `mapstructure:"credential_db"`
	Storage      struct {
		GRPCAddr string `mapstructure:"grpc_addr"`
	} `mapstructure:"storage"`
	Kafka    consumer.Config          `mapstructure:"kafka"`
	OpenAI   provider.OpenAIConfig    `mapstructure:"openai"`
	Piper    provider.PiperConfig     `mapstructure:"piper"`
	IndicTTS provider.IndicTTSConfig  `mapstructure:"indic_tts"`
	Auth     struct {
		JWTPublicKeyPath string `mapstructure:"jwt_public_key_path"`
	} `mapstructure:"auth"`
	Provider struct {
		Type string `mapstructure:"type"`
	} `mapstructure:"provider"`
}

func main() {
	configPath := os.Getenv("TTS_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/tts/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("TTS", configPath)

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8095
	}

	if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		cfg.OpenAI.APIKey = apiKey
	}

	cfg.Obs.ServiceName = "tts"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting tts service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	logger.Info("database connected", zap.String("database", cfg.Database.Database))

	migrationsPath := os.Getenv("TTS_MIGRATIONS_PATH")
	if migrationsPath == "" {
		migrationsPath = "migrations/tts"
	}
	if err := database.Migrate(cfg.Database.DSN(), migrationsPath); err != nil {
		logger.Warn("migration note", zap.Error(err))
	}

	storageConn, err := grpcutil.DialService(cfg.Storage.GRPCAddr)
	if err != nil {
		logger.Fatal("failed to connect to storage service", zap.Error(err))
	}
	defer storageConn.Close()
	storageClient := storagev1.NewStorageServiceClient(storageConn)
	storage := service.NewGRPCStorageClient(storageClient)

	var providers []service.TTSProvider

	switch cfg.Provider.Type {
	case "openai":
		providers = append(providers, provider.NewOpenAIProvider(cfg.OpenAI))
	case "piper":
		providers = append(providers, provider.NewPiperProvider(cfg.Piper))
	case "indic-tts":
		providers = append(providers, provider.NewIndicTTSProvider(cfg.IndicTTS))
	case "auto":
		providers = append(providers, provider.NewPiperProvider(cfg.Piper))
		providers = append(providers, provider.NewIndicTTSProvider(cfg.IndicTTS))
	case "all":
		providers = append(providers, provider.NewOpenAIProvider(cfg.OpenAI))
		providers = append(providers, provider.NewPiperProvider(cfg.Piper))
		providers = append(providers, provider.NewIndicTTSProvider(cfg.IndicTTS))
		providers = append(providers, provider.NewStubProvider())
	default:
		providers = append(providers, provider.NewStubProvider())
	}

	ttsRepo := repository.NewPostgresTTSRepository(pool, logger)
	voiceRepo := repository.NewPostgresVoiceRepository(pool, logger)

	usagePub := service.NewKafkaUsagePublisher(cfg.Kafka.Brokers, cfg.Kafka.CompletedTopic)

	var ttsSvc service.TTSService
	if cfg.CredentialDB.Host != "" {
		credPool, credErr := database.NewPool(ctx, cfg.CredentialDB)
		if credErr != nil {
			logger.Warn("credential DB not available, using static provider config", zap.Error(credErr))
			ttsSvc = service.NewTTSService(providers, ttsRepo, voiceRepo, storage, usagePub)
		} else {
			defer credPool.Close()
			var encKey []byte
			if encKeyPath := os.Getenv("ENCRYPTION_KEY_PATH"); encKeyPath != "" {
				encKey, _ = os.ReadFile(encKeyPath)
			}
			if len(encKey) >= 32 {
				credResolver := service.NewCredentialResolver(credPool, encKey[:32], logger)
				ttsSvc = service.NewTTSServiceWithCredentials(providers, ttsRepo, voiceRepo, storage, usagePub, credResolver, provider.CreateTTSProvider)
				logger.Info("credential resolver initialized for dynamic TTS provider routing")
			} else {
				ttsSvc = service.NewTTSService(providers, ttsRepo, voiceRepo, storage, usagePub)
			}
		}
	} else {
		ttsSvc = service.NewTTSService(providers, ttsRepo, voiceRepo, storage, usagePub)
	}

	cons := consumer.New(cfg.Kafka, ttsSvc)
	go func() {
		if err := cons.Run(ctx); err != nil {
			logger.Error("consumer error", zap.Error(err))
		}
	}()
	defer cons.Close()

	publicKeyData, err := os.ReadFile(cfg.Auth.JWTPublicKeyPath)
	if err != nil {
		logger.Fatal("failed to read JWT public key", zap.Error(err))
	}

	publicKey, err := auth.LoadRSAPublicKey(publicKeyData)
	if err != nil {
		logger.Fatal("failed to parse JWT public key", zap.Error(err))
	}

	jwtValidator := auth.NewLocalJWTValidator(publicKey, "unifiedvoice", "unifiedvoice-api")

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(httputil.SecurityHeadersMiddleware())
	metrics := observability.NewStandardMetrics("tts")
	router.Use(observability.MetricsMiddleware(metrics))
	observability.RegisterMetricsHandler(router)

	healthRegistry := health.NewRegistry()
	healthRegistry.Register(health.KafkaChecker(cfg.Kafka.Brokers))
	health.GinHandler(router, healthRegistry)

	httpHandler := handler.NewHTTPHandler(ttsSvc)
	httpHandler.RegisterRoutes(router, jwtValidator)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 120 * time.Second,
	}

	go func() {
		logger.Info("tts service listening", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	// Start gRPC server for agent-engine delegation
	grpcPort := cfg.Server.GRPCPort
	if grpcPort == 0 {
		grpcPort = 8096
	}
	grpcServer := grpc.NewServer()
	grpcHandler := handler.NewGRPCHandler(ttsSvc, logger)
	grpcHandler.Register(grpcServer)

	grpcLis, err := net.Listen("tcp", fmt.Sprintf(":%d", grpcPort))
	if err != nil {
		logger.Fatal("failed to listen for gRPC", zap.Int("port", grpcPort), zap.Error(err))
	}
	go func() {
		logger.Info("tts gRPC server listening", zap.Int("port", grpcPort))
		if err := grpcServer.Serve(grpcLis); err != nil {
			logger.Fatal("gRPC server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down tts service")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	grpcServer.GracefulStop()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}

	logger.Info("tts service stopped")
}
