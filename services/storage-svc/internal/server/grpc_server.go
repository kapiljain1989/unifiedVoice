package server

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/unifiedvoice/pkg/storage"
	storagev1 "github.com/unifiedvoice/proto/gen/storage/v1"
)

type StorageServer struct {
	storagev1.UnimplementedStorageServiceServer
	client *storage.Client
	logger *zap.Logger
}

func NewStorageServer(client *storage.Client, logger *zap.Logger) *StorageServer {
	return &StorageServer{client: client, logger: logger}
}

func (s *StorageServer) Upload(ctx context.Context, req *storagev1.UploadRequest) (*storagev1.UploadResponse, error) {
	if req.Bucket == "" || req.ObjectPath == "" {
		return nil, status.Error(codes.InvalidArgument, "bucket and object_path are required")
	}

	contentType := req.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	reader := bytes.NewReader(req.Data)
	_, err := s.client.Upload(ctx, req.Bucket, req.ObjectPath, reader, int64(len(req.Data)), contentType)
	if err != nil {
		s.logger.Error("upload failed", zap.String("bucket", req.Bucket), zap.String("path", req.ObjectPath), zap.Error(err))
		return nil, status.Errorf(codes.Internal, "upload failed: %v", err)
	}

	info, err := s.client.Stat(ctx, req.Bucket, req.ObjectPath)
	if err != nil {
		s.logger.Error("stat after upload failed", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "stat failed: %v", err)
	}

	return &storagev1.UploadResponse{
		Bucket:     req.Bucket,
		ObjectPath: req.ObjectPath,
		SizeBytes:  info.Size,
		Etag:       info.ETag,
	}, nil
}

func (s *StorageServer) Download(ctx context.Context, req *storagev1.DownloadRequest) (*storagev1.DownloadResponse, error) {
	if req.Bucket == "" || req.ObjectPath == "" {
		return nil, status.Error(codes.InvalidArgument, "bucket and object_path are required")
	}

	reader, err := s.client.Download(ctx, req.Bucket, req.ObjectPath)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "object not found: %v", err)
	}
	defer reader.Close()

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(reader); err != nil {
		return nil, status.Errorf(codes.Internal, "reading object: %v", err)
	}

	info, _ := s.client.Stat(ctx, req.Bucket, req.ObjectPath)

	return &storagev1.DownloadResponse{
		Data:        buf.Bytes(),
		ContentType: info.ContentType,
		SizeBytes:   info.Size,
	}, nil
}

func (s *StorageServer) GeneratePresignedURL(ctx context.Context, req *storagev1.PresignedURLRequest) (*storagev1.PresignedURLResponse, error) {
	if req.Bucket == "" || req.ObjectPath == "" {
		return nil, status.Error(codes.InvalidArgument, "bucket and object_path are required")
	}

	expiry := time.Duration(req.ExpirySeconds) * time.Second
	if expiry <= 0 {
		expiry = 15 * time.Minute
	}

	var url string
	var err error

	switch req.Method {
	case "PUT":
		url, err = s.client.PresignedPutURL(ctx, req.Bucket, req.ObjectPath, expiry)
	default:
		url, err = s.client.PresignedGetURL(ctx, req.Bucket, req.ObjectPath, expiry)
	}

	if err != nil {
		return nil, status.Errorf(codes.Internal, "generating presigned URL: %v", err)
	}

	return &storagev1.PresignedURLResponse{
		Url:       url,
		ExpiresAt: timestamppb.New(time.Now().Add(expiry)),
	}, nil
}

func (s *StorageServer) Delete(ctx context.Context, req *storagev1.DeleteRequest) (*storagev1.DeleteResponse, error) {
	if req.Bucket == "" || req.ObjectPath == "" {
		return nil, status.Error(codes.InvalidArgument, "bucket and object_path are required")
	}

	if err := s.client.Delete(ctx, req.Bucket, req.ObjectPath); err != nil {
		return nil, status.Errorf(codes.Internal, "deleting object: %v", err)
	}

	return &storagev1.DeleteResponse{}, nil
}

func (s *StorageServer) Stat(ctx context.Context, req *storagev1.StatRequest) (*storagev1.StatResponse, error) {
	if req.Bucket == "" || req.ObjectPath == "" {
		return nil, status.Error(codes.InvalidArgument, "bucket and object_path are required")
	}

	info, err := s.client.Stat(ctx, req.Bucket, req.ObjectPath)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "object not found: %v", err)
	}

	metadata := make(map[string]string)
	for k, v := range info.UserMetadata {
		metadata[k] = v
	}

	return &storagev1.StatResponse{
		Bucket:       req.Bucket,
		ObjectPath:   req.ObjectPath,
		SizeBytes:    info.Size,
		ContentType:  info.ContentType,
		Etag:         info.ETag,
		LastModified: timestamppb.New(info.LastModified),
		Metadata:     metadata,
	}, nil
}

func (s *StorageServer) EnsureBuckets(ctx context.Context, buckets []string) error {
	for _, b := range buckets {
		if err := s.client.EnsureBucket(ctx, b); err != nil {
			return fmt.Errorf("ensuring bucket %s: %w", b, err)
		}
		s.logger.Info("bucket ready", zap.String("bucket", b))
	}
	return nil
}
