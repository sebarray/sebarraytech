package objectstore

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var ErrUnavailable = errors.New("object_store_unavailable")

type Config struct {
	Endpoint       string
	PublicEndpoint string
	AccessKey      string
	SecretKey      string
	UseSSL         bool
	Region         string
	Buckets        []string
}

type ObjectInfo struct {
	Size        int64
	ContentType string
}

type Store struct {
	client        *minio.Client
	presignClient *minio.Client
	region        string
}

func New(ctx context.Context, cfg Config) (*Store, error) {
	region := strings.TrimSpace(cfg.Region)
	if region == "" {
		region = "us-east-1"
	}

	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
		Region: region,
	})
	if err != nil {
		return nil, err
	}
	publicEndpoint := cfg.PublicEndpoint
	if publicEndpoint == "" {
		publicEndpoint = cfg.Endpoint
	}
	presignClient, err := minio.New(publicEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
		Region: region,
	})
	if err != nil {
		return nil, err
	}

	store := &Store{client: client, presignClient: presignClient, region: region}
	for _, bucket := range cfg.Buckets {
		if bucket == "" {
			continue
		}
		if err := store.EnsureBucket(ctx, bucket); err != nil {
			return nil, err
		}
	}

	return store, nil
}

func (s *Store) EnsureBucket(ctx context.Context, bucket string) error {
	exists, err := s.client.BucketExists(ctx, bucket)
	if err != nil {
		return wrapAvailability(err)
	}
	if exists {
		return nil
	}
	return wrapAvailability(s.client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{Region: s.region}))
}

func (s *Store) PresignedPutURL(ctx context.Context, bucket string, objectKey string, expires time.Duration) (string, error) {
	uploadURL, err := s.presignClient.PresignedPutObject(ctx, bucket, objectKey, expires)
	if err != nil {
		return "", wrapAvailability(err)
	}
	return uploadURL.String(), nil
}

func (s *Store) WriteObject(ctx context.Context, bucket string, objectKey string, reader io.Reader, sizeBytes int64, contentType string) error {
	_, err := s.client.PutObject(ctx, bucket, objectKey, reader, sizeBytes, minio.PutObjectOptions{ContentType: contentType})
	return wrapAvailability(err)
}

func (s *Store) StatObject(ctx context.Context, bucket string, objectKey string) (*ObjectInfo, error) {
	info, err := s.client.StatObject(ctx, bucket, objectKey, minio.StatObjectOptions{})
	if err != nil {
		return nil, wrapAvailability(err)
	}
	return &ObjectInfo{Size: info.Size, ContentType: info.ContentType}, nil
}

func (s *Store) ReadObject(ctx context.Context, bucket string, objectKey string) (io.ReadCloser, error) {
	reader, err := s.client.GetObject(ctx, bucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, wrapAvailability(err)
	}
	return reader, nil
}

func (s *Store) DeleteObject(ctx context.Context, bucket string, objectKey string) error {
	return wrapAvailability(s.client.RemoveObject(ctx, bucket, objectKey, minio.RemoveObjectOptions{}))
}

func NormalizeEndpoint(endpoint string, useSSL bool) string {
	scheme := "http"
	if useSSL {
		scheme = "https"
	}
	return (&url.URL{Scheme: scheme, Host: endpoint}).String()
}

func wrapAvailability(err error) error {
	if err == nil {
		return nil
	}
	if isUnavailable(err) {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return err
}

func isUnavailable(err error) bool {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return true
	}

	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}

	message := strings.ToLower(err.Error())
	return strings.Contains(message, "connection refused") ||
		strings.Contains(message, "no such host") ||
		strings.Contains(message, "i/o timeout")
}
