package service

import (
	"context"
	"fmt"

	"google.golang.org/grpc"

	storagev1 "github.com/unifiedvoice/proto/gen/storage/v1"
)

type StorageGRPCClient interface {
	Upload(ctx context.Context, in *storagev1.UploadRequest, opts ...grpc.CallOption) (*storagev1.UploadResponse, error)
}

type grpcFileUploader struct {
	client StorageGRPCClient
}

func NewGRPCFileUploader(client StorageGRPCClient) FileUploader {
	return &grpcFileUploader{client: client}
}

func (u *grpcFileUploader) Upload(ctx context.Context, bucket, objectPath string, data []byte, contentType string) (string, error) {
	resp, err := u.client.Upload(ctx, &storagev1.UploadRequest{
		Bucket:      bucket,
		ObjectPath:  objectPath,
		Data:        data,
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("storage gRPC upload: %w", err)
	}
	return resp.Etag, nil
}
