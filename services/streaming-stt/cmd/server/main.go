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

	pkgauth "github.com/unifiedvoice/pkg/auth"
	pkgconfig "github.com/unifiedvoice/pkg/config"
	pkgdb "github.com/unifiedvoice/pkg/database"
	"github.com/unifiedvoice/pkg/health"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/streaming-stt/internal/handler"
	"github.com/unifiedvoice/services/streaming-stt/internal/repository"
	"github.com/unifiedvoice/services/streaming-stt/internal/service"
)

type Config struct {
	Server struct {
		Port     int `mapstructure:"port"`
		GRPCPort int `mapstructure:"grpc_port"`
	} `mapstructure:"server"`
	Obs                       observability.Config `mapstructure:"obs"`
	Database                  pkgdb.Config         `mapstructure:"database"`
	CredentialDB              pkgdb.Config         `mapstructure:"credential_db"`
	Auth                      AuthConfig           `mapstructure:"auth"`
	Provider                  ProviderConfig       `mapstructure:"provider"`
	MaxConcurrentStreams      int                  `mapstructure:"max_concurrent_streams"`
	MaxSessionDurationSeconds int                  `mapstructure:"max_session_duration_seconds"`
}

type AuthConfig struct {
	JWTPublicKeyPath string `mapstructure:"jwt_public_key_path"`
}

type ProviderConfig struct {
	Type           string `mapstructure:"type"`
	BaseURL        string `mapstructure:"base_url"`
	Model          string `mapstructure:"model"`
	DiarizationURL string `mapstructure:"diarization_url"`
}

func main() {
	configPath := os.Getenv("STREAMING_STT_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/streaming-stt/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("STREAMING_STT", configPath)

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8091
	}

	cfg.Obs.ServiceName = "streaming-stt"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting streaming-stt service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize database
	pool, err := pkgdb.NewPool(ctx, cfg.Database)
	if err != nil {
		logger.Fatal("failed to create database pool", zap.Error(err))
	}
	defer pool.Close()

	// Run migrations
	migrationsDir := "migrations/streaming"
	if err := pkgdb.Migrate(cfg.Database.DSN(), migrationsDir); err != nil {
		logger.Fatal("failed to run migrations", zap.Error(err))
	}

	// Load JWT public key
	var jwtValidator pkgauth.TokenValidator
	if cfg.Auth.JWTPublicKeyPath != "" {
		publicKeyPEM, err := os.ReadFile(cfg.Auth.JWTPublicKeyPath)
		if err != nil {
			logger.Fatal("failed to read JWT public key", zap.Error(err))
		}

		publicKey, err := pkgauth.LoadRSAPublicKey(publicKeyPEM)
		if err != nil {
			logger.Fatal("failed to parse JWT public key", zap.Error(err))
		}

		jwtValidator = pkgauth.NewLocalJWTValidator(publicKey, "unifiedvoice", "unifiedvoice-api")
	} else {
		// Fallback: create a stub validator for testing
		jwtValidator = &stubValidator{}
	}

	// Initialize repository
	sessionRepo := repository.NewPostgresSessionRepository(pool)

	agentEngineURL := os.Getenv("AGENT_ENGINE_URL")
	providerType := cfg.Provider.Type
	if agentEngineURL != "" && providerType == "" {
		providerType = "agent-engine"
	}
	diarizationURL := cfg.Provider.DiarizationURL
	if envURL := os.Getenv("DIARIZATION_URL"); envURL != "" {
		diarizationURL = envURL
	}

	var credResolver *service.CredentialResolver
	if cfg.CredentialDB.Host != "" {
		credPool, err := pkgdb.NewPool(ctx, cfg.CredentialDB)
		if err != nil {
			logger.Warn("credential DB not available, using static provider config", zap.Error(err))
		} else {
			defer credPool.Close()
			var encKey []byte
			encKeyPath := os.Getenv("ENCRYPTION_KEY_PATH")
			if encKeyPath != "" {
				encKey, err = os.ReadFile(encKeyPath)
				if err != nil {
					logger.Warn("could not read encryption key", zap.Error(err))
				}
			}
			if len(encKey) >= 32 {
				credResolver = service.NewCredentialResolver(credPool, encKey[:32], logger)
				logger.Info("credential resolver initialized for dynamic provider routing")
			}
		}
	}

	streamingSvc := service.NewStreamingService(sessionRepo, service.ProviderConfig{
		Type:    providerType,
		BaseURL: cfg.Provider.BaseURL,
		Model:   cfg.Provider.Model,
	}, agentEngineURL, diarizationURL, credResolver)

	// Set up Gin router
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(httputil.SecurityHeadersMiddleware())
	metrics := observability.NewStandardMetrics("streaming-stt")
	router.Use(observability.MetricsMiddleware(metrics))
	observability.RegisterMetricsHandler(router)

	// Register WebSocket routes
	handler.RegisterRoutes(router, streamingSvc, jwtValidator)

	// Health checks
	healthRegistry := health.NewRegistry()
	health.GinHandler(router, healthRegistry)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  0,            // No timeout for WebSocket
		WriteTimeout: 60 * time.Second,
	}

	go func() {
		logger.Info("streaming-stt service listening", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	// Start gRPC server for agent-engine delegation
	grpcPort := cfg.Server.GRPCPort
	if grpcPort == 0 {
		grpcPort = 8092
	}
	grpcServer := grpc.NewServer()
	grpcHandler := handler.NewGRPCHandler(streamingSvc, logger)
	grpcHandler.Register(grpcServer)

	grpcLis, err := net.Listen("tcp", fmt.Sprintf(":%d", grpcPort))
	if err != nil {
		logger.Fatal("failed to listen for gRPC", zap.Int("port", grpcPort), zap.Error(err))
	}
	go func() {
		logger.Info("streaming-stt gRPC server listening", zap.Int("port", grpcPort))
		if err := grpcServer.Serve(grpcLis); err != nil {
			logger.Fatal("gRPC server error", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down streaming-stt service")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	grpcServer.GracefulStop()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}

	logger.Info("streaming-stt service stopped")
}

// stubValidator is a fallback JWT validator for testing without a real public key
type stubValidator struct{}

func (s *stubValidator) ValidateJWT(token string) (*pkgauth.UserContext, error) {
	// For stub, accept any non-empty token and return a test user context
	if token == "" {
		return nil, fmt.Errorf("empty token")
	}
	return &pkgauth.UserContext{
		UserID:      "test-user",
		TenantID:    "test-tenant",
		OrgID:       "test-org",
		Roles:       []string{"user"},
		Permissions: []string{},
	}, nil
}
