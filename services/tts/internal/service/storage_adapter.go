package service

import (
	"context"
	"fmt"

	"google.golang.org/grpc"

	storagev1 "github.com/unifiedvoice/proto/gen/storage/v1"
)

type StorageGRPCClient interface {
	Upload(ctx context.Context, in *storagev1.UploadRequest, opts ...grpc.CallOption) (*storagev1.UploadResponse, error)
	GeneratePresignedURL(ctx context.Context, in *storagev1.PresignedURLRequest, opts ...grpc.CallOption) (*storagev1.PresignedURLResponse, error)
	Download(ctx context.Context, in *storagev1.DownloadRequest, opts ...grpc.CallOption) (*storagev1.DownloadResponse, error)
}

type grpcStorageClient struct {
	client StorageGRPCClient
}

func NewGRPCStorageClient(client StorageGRPCClient) StorageClient {
	return &grpcStorageClient{client: client}
}

func (s *grpcStorageClient) Upload(ctx context.Context, bucket, objectPath string, data []byte, contentType string) (string, error) {
	resp, err := s.client.Upload(ctx, &storagev1.UploadRequest{
		Bucket:      bucket,
		ObjectPath:  objectPath,
		Data:        data,
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("storage gRPC upload: %w", err)
	}
	return resp.ObjectPath, nil
}

func (s *grpcStorageClient) GeneratePresignedURL(ctx context.Context, bucket, objectPath string) (string, error) {
	resp, err := s.client.GeneratePresignedURL(ctx, &storagev1.PresignedURLRequest{
		Bucket:        bucket,
		ObjectPath:    objectPath,
		Method:        "GET",
		ExpirySeconds: 3600,
	})
	if err != nil {
		return "", fmt.Errorf("storage gRPC presign: %w", err)
	}
	return resp.Url, nil
}

func (s *grpcStorageClient) Download(ctx context.Context, bucket, objectPath string) ([]byte, string, error) {
	resp, err := s.client.Download(ctx, &storagev1.DownloadRequest{
		Bucket:     bucket,
		ObjectPath: objectPath,
	})
	if err != nil {
		return nil, "", fmt.Errorf("storage gRPC download: %w", err)
	}
	return resp.Data, resp.ContentType, nil
}
