package service

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"google.golang.org/grpc"

	storagev1 "github.com/unifiedvoice/proto/gen/storage/v1"
)

type StorageGRPCClient interface {
	Upload(ctx context.Context, in *storagev1.UploadRequest, opts ...grpc.CallOption) (*storagev1.UploadResponse, error)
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
	if _, err := io.Copy(buf, bytes.NewReader(resp.Data)); err != nil {
		return nil, fmt.Errorf("reading download response: %w", err)
	}
	return buf.Bytes(), nil
}

func (s *grpcStorageClient) Upload(ctx context.Context, bucket, objectPath string, data []byte, contentType string) error {
	_, err := s.client.Upload(ctx, &storagev1.UploadRequest{
		Bucket:      bucket,
		ObjectPath:  objectPath,
		Data:        data,
		ContentType: contentType,
	})
	if err != nil {
		return fmt.Errorf("storage gRPC upload: %w", err)
	}
	return nil
}
