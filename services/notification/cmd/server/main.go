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
	"github.com/unifiedvoice/pkg/auth"
	"github.com/unifiedvoice/pkg/database"
	"github.com/unifiedvoice/pkg/health"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/notification/internal/consumer"
	"github.com/unifiedvoice/services/notification/internal/handler"
	"github.com/unifiedvoice/services/notification/internal/repository"
	"github.com/unifiedvoice/services/notification/internal/service"
)

type Config struct {
	Server struct {
		Port int `mapstructure:"port"`
	} `mapstructure:"server"`
	Obs          observability.Config         `mapstructure:"obs"`
	Database     database.Config              `mapstructure:"database"`
	Kafka        consumer.Config              `mapstructure:"kafka"`
	AgentKafka   consumer.AgentConsumerConfig  `mapstructure:"agent_kafka"`
	Auth     struct {
		JWTPublicKeyPath string `mapstructure:"jwt_public_key_path"`
	} `mapstructure:"auth"`
}

func main() {
	configPath := os.Getenv("NOTIFICATION_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/notification/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("NOTIFICATION", configPath)

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8090
	}

	cfg.Obs.ServiceName = "notification"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting notification service")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize database
	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	logger.Info("database connected", zap.String("database", cfg.Database.Database))

	// Run migrations
	migrationsPath := os.Getenv("NOTIFICATION_MIGRATIONS_PATH")
	if migrationsPath == "" {
		migrationsPath = "migrations/notification"
	}
	if err := database.Migrate(cfg.Database.DSN(), migrationsPath); err != nil {
		logger.Warn("migration note", zap.Error(err))
	}

	// Initialize JWT validator
	publicKeyData, err := os.ReadFile(cfg.Auth.JWTPublicKeyPath)
	if err != nil {
		logger.Fatal("failed to read JWT public key", zap.Error(err))
	}

	publicKey, err := auth.LoadRSAPublicKey(publicKeyData)
	if err != nil {
		logger.Fatal("failed to parse JWT public key", zap.Error(err))
	}

	jwtValidator := auth.NewLocalJWTValidator(publicKey, "unifiedvoice", "unifiedvoice-api")

	// Initialize repository and services
	webhookRepo := repository.NewPostgresWebhookRepository(pool, logger)
	notifRepo := repository.NewPostgresNotificationRepository(pool, logger)
	dispatcher := service.NewWebhookDispatcher(webhookRepo, logger)
	notificationSvc := service.NewNotificationService(webhookRepo, notifRepo, dispatcher, logger)

	// Start Kafka consumers
	cons := consumer.New(cfg.Kafka, notificationSvc)
	go func() {
		if err := cons.Run(ctx); err != nil {
			logger.Error("consumer error", zap.Error(err))
		}
	}()
	defer cons.Close()

	if cfg.AgentKafka.AgentLifecycleTopic != "" {
		agentCons := consumer.NewAgentConsumer(cfg.AgentKafka, notificationSvc)
		go func() {
			if err := agentCons.Run(ctx); err != nil {
				logger.Error("agent consumer error", zap.Error(err))
			}
		}()
		defer agentCons.Close()
	}

	// Set up HTTP server
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(httputil.SecurityHeadersMiddleware())
	metrics := observability.NewStandardMetrics("notification")
	router.Use(observability.MetricsMiddleware(metrics))
	observability.RegisterMetricsHandler(router)

	// Health checks
	healthRegistry := health.NewRegistry()
	healthRegistry.Register(health.KafkaChecker(cfg.Kafka.Brokers))
	health.GinHandler(router, healthRegistry)

	// Register webhook routes
	httpHandler := handler.NewHTTPHandler(notificationSvc)
	httpHandler.RegisterRoutes(router, jwtValidator)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	go func() {
		logger.Info("notification service listening", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down notification service")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}

	logger.Info("notification service stopped")
}
