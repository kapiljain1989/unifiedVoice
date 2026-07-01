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

	"github.com/unifiedvoice/pkg/audit"
	pkgauth "github.com/unifiedvoice/pkg/auth"
	"github.com/unifiedvoice/pkg/cache"
	pkgconfig "github.com/unifiedvoice/pkg/config"
	"github.com/unifiedvoice/pkg/database"
	"github.com/unifiedvoice/pkg/health"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/auth/internal/handler"
	"github.com/unifiedvoice/services/auth/internal/repository"
	"github.com/unifiedvoice/services/auth/internal/service"
)

type Config struct {
	Server struct {
		Port int    `mapstructure:"port"`
		Mode string `mapstructure:"mode"`
	} `mapstructure:"server"`
	Database database.Config    `mapstructure:"database"`
	Redis    cache.Config       `mapstructure:"redis"`
	Obs      observability.Config `mapstructure:"obs"`
	JWT struct {
		PrivateKeyPath string `mapstructure:"private_key_path"`
		PublicKeyPath  string `mapstructure:"public_key_path"`
		Issuer         string `mapstructure:"issuer"`
		Audience       string `mapstructure:"audience"`
	} `mapstructure:"jwt"`
	Kafka struct {
		Brokers []string `mapstructure:"brokers"`
	} `mapstructure:"kafka"`
	AgentEngine struct {
		URL string `mapstructure:"url"`
	} `mapstructure:"agent_engine"`
}

func main() {
	configPath := os.Getenv("AUTH_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/auth/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("AUTH", configPath)

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	if cfg.JWT.Issuer == "" {
		cfg.JWT.Issuer = "unifiedvoice"
	}
	if cfg.JWT.Audience == "" {
		cfg.JWT.Audience = "unifiedvoice-api"
	}

	// Observability
	cfg.Obs.ServiceName = "auth"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting auth service")

	ctx := context.Background()

	// Database
	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	// Run migrations
	migrationsPath := os.Getenv("AUTH_MIGRATIONS_PATH")
	if migrationsPath == "" {
		migrationsPath = "migrations/auth"
	}
	if err := database.Migrate(cfg.Database.DSN(), migrationsPath); err != nil {
		logger.Warn("migration note", zap.Error(err))
	}

	// Redis
	redisCache := cache.New(cfg.Redis)
	defer redisCache.Close()

	// JWT keys
	privateKeyData, err := os.ReadFile(cfg.JWT.PrivateKeyPath)
	if err != nil {
		logger.Fatal("failed to read JWT private key", zap.Error(err))
	}
	publicKeyData, err := os.ReadFile(cfg.JWT.PublicKeyPath)
	if err != nil {
		logger.Fatal("failed to read JWT public key", zap.Error(err))
	}

	privateKey, err := pkgauth.LoadRSAPrivateKey(privateKeyData)
	if err != nil {
		logger.Fatal("failed to parse JWT private key", zap.Error(err))
	}
	publicKey, err := pkgauth.LoadRSAPublicKey(publicKeyData)
	if err != nil {
		logger.Fatal("failed to parse JWT public key", zap.Error(err))
	}

	jwtIssuer := pkgauth.NewJWTIssuer(privateKey, cfg.JWT.Issuer, cfg.JWT.Audience)
	jwtValidator := pkgauth.NewLocalJWTValidator(publicKey, cfg.JWT.Issuer, cfg.JWT.Audience)

	// Repository layer — concrete implementations injected into service layer
	userRepo := repository.NewPostgresUserRepo(pool)
	orgRepo := repository.NewPostgresOrgRepo(pool)
	memberRepo := repository.NewPostgresOrgMemberRepo(pool)
	tokenRepo := repository.NewPostgresRefreshTokenRepo(pool)
	attemptRepo := repository.NewPostgresLoginAttemptRepo(pool)
	apiKeyRepo := repository.NewPostgresAPIKeyRepo(pool)

	// RAGFlow provisioner (optional — fires on registration)
	var ragflowProvisioner service.RAGFlowProvisioner
	if cfg.AgentEngine.URL != "" {
		ragflowProvisioner = service.NewHTTPRAGFlowProvisioner(cfg.AgentEngine.URL)
		logger.Info("ragflow auto-provisioning enabled", zap.String("agent_engine_url", cfg.AgentEngine.URL))
	}

	// Service layer — depends on repository interfaces (Dependency Inversion)
	authService := service.NewAuthService(
		userRepo, orgRepo, memberRepo, tokenRepo, attemptRepo,
		jwtIssuer, jwtValidator, ragflowProvisioner,
	)
	userService := service.NewUserService(userRepo, orgRepo, tokenRepo)
	apiKeyService := service.NewAPIKeyService(apiKeyRepo, memberRepo, userRepo, orgRepo)
	apiKeyValidator := service.NewAPIKeyValidator(apiKeyRepo, memberRepo, userRepo, orgRepo)
	memberService := service.NewOrgMemberService(memberRepo, userRepo, tokenRepo)
	mfaService := service.NewMFAService(userRepo, tokenRepo)

	// Audit logging
	var auditProducer *kafka.Producer
	if len(cfg.Kafka.Brokers) > 0 {
		auditProducer = kafka.NewProducer(kafka.ProducerConfig{
			Brokers: cfg.Kafka.Brokers,
			Topic:   "audit.events",
		})
	}
	auditLogger := audit.NewLogger(pool, auditProducer, logger)
	defer auditLogger.Close()

	// Handler layer — depends on service interfaces (Dependency Inversion)
	httpHandler := handler.NewHTTPHandler(authService, userService, apiKeyService, memberService, mfaService, auditLogger, redisCache)

	// Health checks
	healthRegistry := health.NewRegistry()
	healthRegistry.Register(health.PostgresChecker(pool))
	healthRegistry.Register(health.RedisChecker(redisCache.Client()))

	// Gin router
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(httputil.SecurityHeadersMiddleware())
	metrics := observability.NewStandardMetrics("auth")
	router.Use(observability.MetricsMiddleware(metrics))
	observability.RegisterMetricsHandler(router)

	health.GinHandler(router, healthRegistry)
	httpHandler.RegisterRoutes(router, jwtValidator, apiKeyValidator)

	// HTTP server with graceful shutdown
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("auth service listening", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down auth service")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}

	logger.Info("auth service stopped")
}
