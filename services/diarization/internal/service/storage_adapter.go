package service

import (
	"bytes"
	"context"
	"fmt"

	"google.golang.org/grpc"

	storagev1 "github.com/unifiedvoice/proto/gen/storage/v1"
)

type StorageClient interface {
	Download(ctx context.Context, bucket, objectPath string) ([]byte, error)
}

type StorageGRPCClient interface {
	Download(ctx context.Context, in *storagev1.DownloadRequest, opts ...grpc.CallOption) (*storagev1.DownloadResponse, error)
}

type grpcStorageClient struct {
	client StorageGRPCClient
}

func NewGRPCStorageClient(client StorageGRPCClient) StorageClient {
	return &grpcStorageClient{client: client}
}

func (s *grpcStorageClient) Download(ctx context.Context, bucket, objectPath string) ([]byte, error) {
	resp, err := s.client.Download(ctx, &storagev1.DownloadRequest{
		Bucket:     bucket,
		ObjectPath: objectPath,
	})
	if err != nil {
		return nil, fmt.Errorf("storage gRPC download: %w", err)
	}

	buf := &bytes.Buffer{}
	buf.Write(resp.Data)
	return buf.Bytes(), nil
}
