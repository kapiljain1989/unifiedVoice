package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pkgconfig "github.com/unifiedvoice/pkg/config"
	"github.com/unifiedvoice/pkg/grpcutil"
	"github.com/unifiedvoice/pkg/health"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/pkg/storage"
	storagev1 "github.com/unifiedvoice/proto/gen/storage/v1"
	"github.com/unifiedvoice/services/storage-svc/internal/server"
)

type Config struct {
	Server struct {
		GRPCPort int `mapstructure:"grpc_port"`
	} `mapstructure:"server"`
	MinIO   storage.Config       `mapstructure:"minio"`
	Obs     observability.Config `mapstructure:"obs"`
	Buckets []string             `mapstructure:"buckets"`
}

func main() {
	configPath := os.Getenv("STORAGE_CONFIG_PATH")
	if configPath == "" {
		configPath = "services/storage-svc/config.yaml"
	}

	cfg := pkgconfig.MustLoad[Config]("STORAGE", configPath)

	if cfg.Server.GRPCPort == 0 {
		cfg.Server.GRPCPort = 9050
	}

	cfg.Obs.ServiceName = "storage-svc"
	cleanup, err := observability.Init(cfg.Obs)
	if err != nil {
		panic(fmt.Sprintf("failed to init observability: %v", err))
	}
	defer cleanup()

	logger := observability.Logger()
	logger.Info("starting storage service")

	ctx := context.Background()

	minioClient, err := storage.New(cfg.MinIO)
	if err != nil {
		logger.Fatal("failed to connect to MinIO", zap.Error(err))
	}

	storageSrv := server.NewStorageServer(minioClient, logger)

	if err := storageSrv.EnsureBuckets(ctx, cfg.Buckets); err != nil {
		logger.Fatal("failed to ensure buckets", zap.Error(err))
	}

	healthRegistry := health.NewRegistry()
	healthRegistry.Register(health.MinIOChecker(minioClient.Raw()))

	grpcServer := grpc.NewServer(
		grpc.MaxRecvMsgSize(50*1024*1024),
		grpc.MaxSendMsgSize(50*1024*1024),
		grpc.ChainUnaryInterceptor(
			grpcutil.RecoveryInterceptor(),
			grpcutil.LoggingInterceptor(),
		),
	)
	storagev1.RegisterStorageServiceServer(grpcServer, storageSrv)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.GRPCPort))
	if err != nil {
		logger.Fatal("failed to listen", zap.Int("port", cfg.Server.GRPCPort), zap.Error(err))
	}

	go func() {
		logger.Info("storage service listening", zap.Int("grpc_port", cfg.Server.GRPCPort))
		if err := grpcServer.Serve(lis); err != nil {
			logger.Fatal("gRPC server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down storage service")
	grpcServer.GracefulStop()
	logger.Info("storage service stopped")
}
