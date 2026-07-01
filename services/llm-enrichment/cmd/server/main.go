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
	pkgconfig "github.com/unifiedvoice/pkg/config"
	"github.com/unifiedvoice/pkg/database"
	"github.com/unifiedvoice/pkg/health"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/llm-enrichment/internal/consumer"
	"github.com/unifiedvoice/services/llm-enrichment/internal/handler"
	"github.com/unifiedvoice/services/llm-enrichment/internal/provider"
	"github.com/unifiedvoice/services/llm-enrichment/internal/repository"
	"github.com/unifiedvoice/services/llm-enrichment/internal/service"
)

type Config struct {
	Server struct {
		Port int `mapstructure:"port"`
	} `mapstructure:"server"`
	Obs        observability.Config `mapstructure:"obs"`
	Database   database.Config      `mapstructure:"database"`
	Kafka      consumer.Config      `mapstructure:"kafka"`
	Transcript struct {
		BaseURL string `mapstructure:"base_url"`
	} `mapstructure:"transcript"`
	Provider struct {
		Type string `mapstructure:"type"`
	} `mapstructure:"provider"`
	Vertex      provider.VertexConfig `mapstructure:"vertex"`
	OpenAI      provider.OpenAIConfig `mapstructure:"openai"`
	AgentEngine struct {
		BaseURL string `mapstructure:"base_url"`
	} `mapstructure:"agent_engine"`
	Auth struct {
		JWTPublicKeyPath string `mapstructure:"jwt_public_key_path"`
		Issuer           string `mapstructure:"issuer"`
		Audience         string `mapstructure:"audience"`
	} `mapstructure:"auth"`
}

func main() {
	configPath := os.Getenv("LLM_ENRICHMENT_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/llm-enrichment/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("LLM_ENRICHMENT", configPath)

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8096
	}

	if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		cfg.OpenAI.APIKey = apiKey
	}

	if projectID := os.Getenv("VERTEX_PROJECT_ID"); projectID != "" {
		cfg.Vertex.ProjectID = projectID
	}

	cfg.Obs.ServiceName = "llm-enrichment"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting llm-enrichment service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	logger.Info("database connected", zap.String("database", cfg.Database.Database))

	migrationsPath := os.Getenv("LLM_ENRICHMENT_MIGRATIONS_PATH")
	if migrationsPath == "" {
		migrationsPath = "migrations/enrichment"
	}
	if err := database.Migrate(cfg.Database.DSN(), migrationsPath); err != nil {
		logger.Warn("migration note", zap.Error(err))
	}

	var providers []service.LLMProvider

	switch cfg.Provider.Type {
	case "vertex":
		providers = append(providers, provider.NewVertexProvider(cfg.Vertex))
	case "openai":
		providers = append(providers, provider.NewOpenAIProvider(cfg.OpenAI))
	case "all":
		providers = append(providers, provider.NewVertexProvider(cfg.Vertex))
		providers = append(providers, provider.NewOpenAIProvider(cfg.OpenAI))
		providers = append(providers, provider.NewStubProvider())
	default:
		providers = append(providers, provider.NewStubProvider())
	}

	repo := repository.NewPostgresRepository(pool, logger)
	agentEngineURL := cfg.AgentEngine.BaseURL
	if agentEngineURL == "" {
		agentEngineURL = "http://localhost:8097"
	}
	svc := service.NewEnrichmentService(providers, cfg.Provider.Type, repo, cfg.Transcript.BaseURL, agentEngineURL)

	cons := consumer.New(cfg.Kafka, svc)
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
	metrics := observability.NewStandardMetrics("llm-enrichment")
	router.Use(observability.MetricsMiddleware(metrics))
	observability.RegisterMetricsHandler(router)

	healthRegistry := health.NewRegistry()
	healthRegistry.Register(health.KafkaChecker(cfg.Kafka.Brokers))
	health.GinHandler(router, healthRegistry)

	publicKeyPath := cfg.Auth.JWTPublicKeyPath
	if publicKeyPath == "" {
		publicKeyPath = ".keys/jwt-public.pem"
	}
	publicKeyData, err := os.ReadFile(publicKeyPath)
	if err != nil {
		logger.Warn("JWT public key not found, REST API disabled", zap.Error(err))
	} else {
		publicKey, err := pkgauth.LoadRSAPublicKey(publicKeyData)
		if err != nil {
			logger.Fatal("failed to parse JWT public key", zap.Error(err))
		}
		issuer := cfg.Auth.Issuer
		if issuer == "" {
			issuer = "unifiedvoice"
		}
		audience := cfg.Auth.Audience
		if audience == "" {
			audience = "unifiedvoice-api"
		}
		jwtValidator := pkgauth.NewLocalJWTValidator(publicKey, issuer, audience)
		httpHandler := handler.NewHTTPHandler(svc)
		httpHandler.RegisterRoutes(router, jwtValidator)
	}

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 120 * time.Second,
	}

	go func() {
		logger.Info("llm-enrichment service listening", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down llm-enrichment service")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}

	logger.Info("llm-enrichment service stopped")
}
