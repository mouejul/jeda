package storage

import (
	"context"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"jeda-backend/internal/config"
)

type Client struct {
	minioClient *minio.Client
	bucket      string
}

func NewClient(cfg *config.Config) *Client {
	minioClient, err := minio.New(cfg.S3Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.S3AccessKey, cfg.S3SecretKey, ""),
		Secure: false,
	})
	if err != nil {
		panic(err)
	}

	return &Client{
		minioClient: minioClient,
		bucket:      cfg.S3Bucket,
	}
}

func (c *Client) GeneratePresignedURL(ctx context.Context, filename, contentType string, ttl time.Duration) (string, error) {
	url, err := c.minioClient.PresignedPutObject(ctx, c.bucket, filename, ttl)
	if err != nil {
		return "", err
	}
	return url.String(), nil
}
