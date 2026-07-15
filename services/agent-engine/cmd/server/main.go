package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"go.uber.org/zap"

	pkgauth "github.com/unifiedvoice/pkg/auth"
	"github.com/unifiedvoice/pkg/cache"
	pkgconfig "github.com/unifiedvoice/pkg/config"
	"github.com/unifiedvoice/pkg/database"
	"github.com/unifiedvoice/pkg/health"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/pkg/observability"
	pkgkafka "github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/services/agent-engine/internal/consumer"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/handler"
	"github.com/unifiedvoice/services/agent-engine/internal/integration"
	"github.com/unifiedvoice/services/agent-engine/internal/provider"
	"github.com/unifiedvoice/services/agent-engine/internal/repository"
	"github.com/unifiedvoice/services/agent-engine/internal/service"
)

type Config struct {
	Server struct {
		Port int    `mapstructure:"port"`
		Mode string `mapstructure:"mode"`
	} `mapstructure:"server"`
	Database database.Config     `mapstructure:"database"`
	Obs      observability.Config `mapstructure:"obs"`
	Redis    cache.Config         `mapstructure:"redis"`
	Kafka    struct {
		Brokers        []string `mapstructure:"brokers"`
		LifecycleTopic string   `mapstructure:"lifecycle_topic"`
		GroupID        string   `mapstructure:"group_id"`
	} `mapstructure:"kafka"`
	JWT struct {
		PublicKeyPath string `mapstructure:"public_key_path"`
		Issuer        string `mapstructure:"issuer"`
		Audience      string `mapstructure:"audience"`
	} `mapstructure:"jwt"`
	Session struct {
		MaxConcurrent int `mapstructure:"max_concurrent"`
		MaxDurationS  int `mapstructure:"max_duration_s"`
		IdleTimeoutS  int `mapstructure:"idle_timeout_s"`
	} `mapstructure:"session"`
	Encryption struct {
		KeyPath string `mapstructure:"key_path"`
	} `mapstructure:"encryption"`
	RAGFlowMySQL struct {
		DSN string `mapstructure:"dsn"`
	} `mapstructure:"ragflow_mysql"`
	RAGFlowBaseURL string `mapstructure:"ragflow_base_url"`
	LLM            struct {
		Provider  string `mapstructure:"provider"`
		APIKey    string `mapstructure:"api_key"`
		BaseURL   string `mapstructure:"base_url"`
		Model     string `mapstructure:"model"`
		ProjectID string `mapstructure:"project_id"`
		Location  string `mapstructure:"location"`
	} `mapstructure:"llm"`
}

func main() {
	configPath := os.Getenv("AGENT_ENGINE_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/agent-engine/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("AGENT_ENGINE", configPath)

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8097
	}

	cfg.Obs.ServiceName = "agent-engine"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting agent-engine service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	migrationsPath := os.Getenv("AGENT_ENGINE_MIGRATIONS_PATH")
	if migrationsPath == "" {
		migrationsPath = "migrations/agent-engine"
	}
	if err := database.Migrate(cfg.Database.DSN(), migrationsPath); err != nil {
		logger.Warn("migration note", zap.Error(err))
	}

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

	redisClient := cache.New(cfg.Redis)

	kafkaProducer := pkgkafka.NewProducer(pkgkafka.ProducerConfig{
		Brokers: cfg.Kafka.Brokers,
		Topic:   cfg.Kafka.LifecycleTopic,
	})
	defer kafkaProducer.Close()

	lifecycleProducer := consumer.NewKafkaLifecycleProducer(kafkaProducer)

	agentRepo := repository.NewPostgresAgentRepo(pool)
	versionRepo := repository.NewPostgresVersionRepo(pool)
	sessionRepo := repository.NewPostgresSessionRepo(pool)
	credentialRepo := repository.NewPostgresCredentialRepo(pool)
	templateRepo := repository.NewPostgresTemplateRepo(pool)
	settingsRepo := repository.NewPostgresSettingsRepo(pool)
	llmUsageRepo := repository.NewPostgresLLMUsageRepo(pool)

	agentSvc := service.NewAgentService(agentRepo, versionRepo, templateRepo)

	var encryptionKey []byte
	if cfg.Encryption.KeyPath != "" {
		encryptionKey, err = os.ReadFile(cfg.Encryption.KeyPath)
		if err != nil {
			logger.Warn("could not read encryption key, using default", zap.Error(err))
			encryptionKey = make([]byte, 32)
		}
		if len(encryptionKey) > 32 {
			encryptionKey = encryptionKey[:32]
		}
	} else {
		encryptionKey = make([]byte, 32)
	}
	credSvc := service.NewCredentialService(credentialRepo, encryptionKey)

	var provisioningSvc service.RAGFlowProvisioningService
	if cfg.RAGFlowMySQL.DSN != "" {
		mysqlDB, err := sql.Open("mysql", cfg.RAGFlowMySQL.DSN)
		if err != nil {
			logger.Warn("failed to open ragflow mysql", zap.Error(err))
		} else {
			mysqlDB.SetMaxOpenConns(5)
			mysqlDB.SetMaxIdleConns(2)
			mysqlDB.SetConnMaxLifetime(5 * time.Minute)
			defer mysqlDB.Close()

			ragflowUserRepo := repository.NewMySQLRAGFlowUserRepo(mysqlDB)
			ragflowBaseURL := cfg.RAGFlowBaseURL
			if ragflowBaseURL == "" {
				ragflowBaseURL = "http://localhost:9380"
			}
			provisioningSvc = service.NewRAGFlowProvisioningService(ragflowUserRepo, credSvc, ragflowBaseURL)
			logger.Info("ragflow user provisioning enabled")
		}
	}

	maxConcurrent := cfg.Session.MaxConcurrent
	if maxConcurrent == 0 {
		maxConcurrent = 50
	}
	sessionMgr := service.NewSessionManager(sessionRepo, nil, lifecycleProducer, maxConcurrent)

	sttBaseURL := os.Getenv("STT_BASE_URL")
	if sttBaseURL == "" {
		sttBaseURL = "http://whisper:8000"
	}
	sttModel := os.Getenv("STT_MODEL")
	if sttModel == "" {
		sttModel = "Systran/faster-whisper-small"
	}
	providerFactory := provider.NewProviderFactory(map[string]string{
		"stt_base_url": sttBaseURL,
		"stt_model":    sttModel,
	})
	mcpPool := integration.NewMCPConnectionPool()
	defer mcpPool.CloseAll()

	dbQueryRepo := repository.NewDatabaseQueryRepo(pool)
	queryHistoryRepo := repository.NewQueryHistoryRepo(pool)

	var llmProvider provider.LLMStreamingProvider
	llmModel := cfg.LLM.Model
	llmProviderType := cfg.LLM.Provider
	if envProvider := os.Getenv("LLM_PROVIDER"); envProvider != "" {
		llmProviderType = envProvider
	}

	if llmProviderType != "" {
		cred := &domain.DecryptedCredential{
			APIKey:  cfg.LLM.APIKey,
			BaseURL: cfg.LLM.BaseURL,
			Extra:   map[string]string{},
		}

		switch llmProviderType {
		case "vertex-claude":
			projectID := cfg.LLM.ProjectID
			if envPID := os.Getenv("VERTEX_PROJECT_ID"); envPID != "" {
				projectID = envPID
			}
			if envPID := os.Getenv("ANTHROPIC_VERTEX_PROJECT_ID"); envPID != "" {
				projectID = envPID
			}
			location := cfg.LLM.Location
			if envLoc := os.Getenv("VERTEX_LOCATION"); envLoc != "" {
				location = envLoc
			}
			if location == "" {
				location = "us-east5"
			}
			if envModel := os.Getenv("VERTEX_MODEL"); envModel != "" {
				llmModel = envModel
			}
			if llmModel == "" {
				llmModel = "claude-sonnet-4-5"
			}
			cred.Extra["project_id"] = projectID
			cred.Extra["location"] = location
			cred.Extra["model"] = llmModel
		default:
			envKeyMap := map[string]string{
				"openai": "OPENAI_API_KEY", "anthropic": "ANTHROPIC_API_KEY",
				"groq": "GROQ_API_KEY", "mistral": "MISTRAL_API_KEY",
				"deepseek": "DEEPSEEK_API_KEY", "together-ai": "TOGETHER_API_KEY",
				"openrouter": "OPENROUTER_API_KEY",
			}
			envModelMap := map[string]string{
				"openai": "OPENAI_MODEL", "anthropic": "ANTHROPIC_MODEL",
				"groq": "GROQ_MODEL", "mistral": "MISTRAL_MODEL",
			}
			if envVar, ok := envKeyMap[llmProviderType]; ok {
				if envKey := os.Getenv(envVar); envKey != "" {
					cred.APIKey = envKey
				}
			}
			if envVar, ok := envModelMap[llmProviderType]; ok {
				if envModel := os.Getenv(envVar); envModel != "" {
					llmModel = envModel
				}
			}
		}

		if cred.APIKey != "" || llmProviderType == "vertex-claude" || llmProviderType == "ollama" || llmProviderType == "vllm" || llmProviderType == "lmstudio" {
			var err error
			llmProvider, err = providerFactory.CreateLLMProvider(llmProviderType, cred)
			if err != nil {
				logger.Error("failed to create LLM provider", zap.String("provider", llmProviderType), zap.Error(err))
			} else {
				logger.Info("LLM provider enabled", zap.String("provider", llmProviderType), zap.String("model", llmModel))
			}
		} else {
			logger.Warn("LLM provider disabled (no API key)", zap.String("provider", llmProviderType))
		}
	}

	ttsGRPCAddr := os.Getenv("TTS_GRPC_ADDR")
	if ttsGRPCAddr == "" {
		ttsGRPCAddr = "tts:8096"
	}
	defaultTTS := provider.NewServiceProxyTTSProvider(ttsGRPCAddr, "", logger)
	logger.Info("TTS provider enabled", zap.String("provider", "service-proxy"), zap.String("addr", ttsGRPCAddr))

	whisperSTT := provider.NewOpenAISTTProvider("", sttBaseURL, sttModel)
	var defaultSTT provider.STTBatchProvider = whisperSTT.(*provider.OpenAISTTProvider)
	logger.Info("STT provider enabled", zap.String("provider", "whisper"), zap.String("url", sttBaseURL), zap.String("model", sttModel))

	dbSvc := service.NewDatabaseService(credSvc, dbQueryRepo, queryHistoryRepo, llmProvider, llmModel)

	sipRouteRepo := repository.NewPostgresSIPRouteRepo(pool)
	sipSvc := service.NewSIPService(sipRouteRepo)

	feedbackRepo := repository.NewPostgresFeedbackRepo(pool)
	providerCache := service.NewProviderCache(redisClient, settingsRepo, credSvc, providerFactory, logger)
	defer providerCache.Close()
	graphEngine := service.NewGraphExecutionEngine(credSvc, providerFactory, mcpPool, providerCache, llmProvider, defaultTTS, dbSvc, feedbackRepo, llmUsageRepo)

	httpHandler := handler.NewHTTPHandler(agentSvc, credSvc, settingsRepo, sessionRepo, templateRepo, feedbackRepo)
	sttCorrector := service.NewSTTCorrector(providerCache, logger)
	wsHandler := handler.NewWSHandler(agentSvc, graphEngine, sessionMgr, credSvc, dbSvc, sttCorrector)
	ragflowSvc := service.NewRAGFlowManagementService(credSvc)
	rerankerURL := os.Getenv("RERANKER_URL")
	if rerankerURL == "" {
		rerankerURL = "http://tei-reranker:8080"
	}
	ragflowHandler := handler.NewRAGFlowHandler(ragflowSvc, rerankerURL)
	dbHandler := handler.NewDatabaseHandler(dbSvc)
	internalHandler := handler.NewInternalHandler(provisioningSvc, dbSvc, credSvc, providerFactory, llmProvider, defaultSTT)
	sipRouteHandler := handler.NewSIPRouteHandler(sipSvc)
	sipCallHandler := handler.NewSIPCallHandler(sipSvc, graphEngine, sessionMgr, agentSvc, credSvc, providerFactory)
	gatewayURL := os.Getenv("AGENT_ENGINE_GATEWAY_URL")
	if gatewayURL == "" {
		gatewayURL = "http://voice-gateway:8080"
	}
	graphEngine.SetGatewayConfig(gatewayURL, "", nil)

	campaignSvc := service.NewCampaignService(agentSvc, graphEngine, credSvc, gatewayURL, lifecycleProducer)
	campaignHandler := handler.NewCampaignHandler(campaignSvc)

	go sessionMgr.RunCleanup(ctx, 60*time.Second)

	healthRegistry := health.NewRegistry()
	healthRegistry.Register(health.PostgresChecker(pool))

	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(httputil.SecurityHeadersMiddleware())
	metrics := observability.NewStandardMetrics("agent-engine")
	router.Use(observability.MetricsMiddleware(metrics))
	observability.RegisterMetricsHandler(router)

	health.GinHandler(router, healthRegistry)

	httpHandler.RegisterRoutes(router, jwtValidator)
	wsHandler.RegisterRoutes(router, jwtValidator)
	ragflowHandler.RegisterRoutes(router, jwtValidator)
	dbHandler.RegisterRoutes(router, jwtValidator)
	campaignHandler.RegisterRoutes(router, jwtValidator)
	internalHandler.RegisterRoutes(router)

	v1Auth := router.Group("/v1")
	v1Auth.Use(pkgauth.GinMiddleware(jwtValidator))
	sipRouteHandler.RegisterRoutes(v1Auth)
	sipCallHandler.RegisterRoutes(router)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  0,
		WriteTimeout: 10 * time.Minute,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("agent-engine service listening", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down agent-engine service")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}

	logger.Info("agent-engine service stopped")
}
