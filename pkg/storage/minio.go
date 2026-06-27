package storage

import (
	"context"
	"fmt"
	"io"
	"path"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Config struct {
	Endpoint  string `mapstructure:"endpoint"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	UseSSL    bool   `mapstructure:"use_ssl"`
	Region    string `mapstructure:"region"`
}

type Client struct {
	minio *minio.Client
}

func New(cfg Config) (*Client, error) {
	mc, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
		Region: cfg.Region,
	})
	if err != nil {
		return nil, fmt.Errorf("creating minio client: %w", err)
	}
	return &Client{minio: mc}, nil
}

func (c *Client) EnsureBucket(ctx context.Context, bucket string) error {
	exists, err := c.minio.BucketExists(ctx, bucket)
	if err != nil {
		return fmt.Errorf("checking bucket %s: %w", bucket, err)
	}
	if !exists {
		if err := c.minio.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
			return fmt.Errorf("creating bucket %s: %w", bucket, err)
		}
	}
	return nil
}

func (c *Client) Upload(ctx context.Context, bucket, key string, reader io.Reader, size int64, contentType string) (string, error) {
	_, err := c.minio.PutObject(ctx, bucket, key, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("uploading object: %w", err)
	}
	return fmt.Sprintf("%s/%s", bucket, key), nil
}

func (c *Client) Download(ctx context.Context, bucket, key string) (io.ReadCloser, error) {
	obj, err := c.minio.GetObject(ctx, bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("downloading object: %w", err)
	}
	return obj, nil
}

func (c *Client) PresignedGetURL(ctx context.Context, bucket, key string, expiry time.Duration) (string, error) {
	url, err := c.minio.PresignedGetObject(ctx, bucket, key, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("generating presigned get URL: %w", err)
	}
	return url.String(), nil
}

func (c *Client) PresignedPutURL(ctx context.Context, bucket, key string, expiry time.Duration) (string, error) {
	url, err := c.minio.PresignedPutObject(ctx, bucket, key, expiry)
	if err != nil {
		return "", fmt.Errorf("generating presigned put URL: %w", err)
	}
	return url.String(), nil
}

func (c *Client) Delete(ctx context.Context, bucket, key string) error {
	return c.minio.RemoveObject(ctx, bucket, key, minio.RemoveObjectOptions{})
}

func (c *Client) Stat(ctx context.Context, bucket, key string) (minio.ObjectInfo, error) {
	return c.minio.StatObject(ctx, bucket, key, minio.StatObjectOptions{})
}

func (c *Client) Raw() *minio.Client {
	return c.minio
}

// ObjectPath builds the standard path: /{tenant_id}/{category}/{job_id}/{filename}
func ObjectPath(tenantID, category, jobID, filename string) string {
	return path.Join(tenantID, category, jobID, filename)
}
