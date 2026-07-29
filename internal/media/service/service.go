package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	mediaentity "github.com/sebarray/sebarraytech/internal/media/entity"
	"github.com/sebarray/sebarraytech/internal/media/repository"
	"github.com/sebarray/sebarraytech/internal/platform/imageproc"
	"github.com/sebarray/sebarraytech/internal/platform/objectstore"
)

const defaultPresignTTL = 5 * time.Minute

const (
	ObjectPrefixMenuImages      = "menu-images"
	ObjectPrefixQRaliasLogos    = "qralias-logos"
	ObjectPrefixQRaliasReceipts = "qralias-receipts"
)

type ObjectStore interface {
	PresignedPutURL(ctx context.Context, bucket string, objectKey string, expires time.Duration) (string, error)
	WriteObject(ctx context.Context, bucket string, objectKey string, reader io.Reader, sizeBytes int64, contentType string) error
	StatObject(ctx context.Context, bucket string, objectKey string) (*objectstore.ObjectInfo, error)
	ReadObject(ctx context.Context, bucket string, objectKey string) (io.ReadCloser, error)
	DeleteObject(ctx context.Context, bucket string, objectKey string) error
}

type Config struct {
	MediaBucket string
}

type ImageUploadRequest struct {
	OriginalName      string `json:"original_name"`
	OriginalSizeBytes int64  `json:"original_size_bytes"`
	SizeBytes         int64  `json:"size_bytes"`
	Width             int    `json:"width"`
	Height            int    `json:"height"`
	ObjectPrefix      string `json:"-"`
}

type MediaService struct {
	repo       repository.Repository
	store      ObjectStore
	cfg        Config
	now        func() time.Time
	newID      func() string
	presignTTL time.Duration
}

func New(repo repository.Repository, store ObjectStore, cfg Config) *MediaService {
	return &MediaService{
		repo:       repo,
		store:      store,
		cfg:        cfg,
		now:        time.Now,
		newID:      uuid.NewString,
		presignTTL: defaultPresignTTL,
	}
}

func (s *MediaService) CreateImageUpload(ctx context.Context, userID string, req ImageUploadRequest) (*mediaentity.PresignedUpload, error) {
	userID = strings.TrimSpace(userID)
	req.OriginalName = safeOriginalName(req.OriginalName)
	if userID == "" || s.cfg.MediaBucket == "" {
		return nil, mediaentity.ErrInvalidInput
	}
	if err := imageproc.ValidateCandidate(req.OriginalName, req.OriginalSizeBytes); err != nil {
		return nil, err
	}
	if err := imageproc.ValidateOptimizedCandidate(imageproc.ContentTypeWebP, req.SizeBytes, req.Width, req.Height); err != nil {
		return nil, err
	}
	prefix, err := normalizedObjectPrefix(req.ObjectPrefix)
	if err != nil {
		return nil, err
	}

	now := s.now()
	uploadID := s.newID()
	upload := &mediaentity.Upload{
		ID:                uploadID,
		UserID:            userID,
		Bucket:            s.cfg.MediaBucket,
		ObjectKey:         fmt.Sprintf("%s/%s/%s/image.webp", prefix, userID, uploadID),
		ContentType:       imageproc.ContentTypeWebP,
		SizeBytes:         req.SizeBytes,
		Width:             req.Width,
		Height:            req.Height,
		OriginalName:      req.OriginalName,
		OriginalSizeBytes: req.OriginalSizeBytes,
		Status:            mediaentity.UploadStatusPending,
		CreatedAt:         now,
	}
	if err := s.repo.CreateUpload(ctx, upload); err != nil {
		return nil, err
	}

	uploadURL, err := s.store.PresignedPutURL(ctx, upload.Bucket, upload.ObjectKey, s.presignTTL)
	if err != nil {
		return nil, err
	}

	return &mediaentity.PresignedUpload{
		Upload:    *upload,
		UploadURL: uploadURL,
		ExpiresAt: now.Add(s.presignTTL),
	}, nil
}

func (s *MediaService) CompleteImageUpload(ctx context.Context, userID string, uploadID string) (*mediaentity.Upload, error) {
	upload, err := s.repo.GetUploadForUser(ctx, strings.TrimSpace(uploadID), strings.TrimSpace(userID))
	if err != nil {
		return nil, err
	}
	if upload.Status == mediaentity.UploadStatusCompleted {
		return upload, nil
	}

	info, err := s.inspectObject(ctx, upload.Bucket, upload.ObjectKey, imageproc.MaxOriginalBytes)
	if err != nil {
		_ = s.store.DeleteObject(ctx, upload.Bucket, upload.ObjectKey)
		return nil, err
	}
	if err := validateCompletedPreview(info); err != nil {
		_ = s.store.DeleteObject(ctx, upload.Bucket, upload.ObjectKey)
		return nil, err
	}

	now := s.now()
	upload.ContentType = info.ContentType
	upload.SizeBytes = info.SizeBytes
	upload.Width = info.Width
	upload.Height = info.Height
	upload.Status = mediaentity.UploadStatusCompleted
	upload.CompletedAt = &now

	if err := s.repo.CompleteUpload(ctx, upload); err != nil {
		return nil, err
	}
	return upload, nil
}

func (s *MediaService) UploadImageObject(ctx context.Context, userID string, uploadID string, reader io.Reader, sizeBytes int64) (*mediaentity.Upload, error) {
	upload, err := s.repo.GetUploadForUser(ctx, strings.TrimSpace(uploadID), strings.TrimSpace(userID))
	if err != nil {
		return nil, err
	}
	if upload.Status == mediaentity.UploadStatusCompleted {
		return upload, nil
	}
	if upload.Bucket != s.cfg.MediaBucket {
		return nil, mediaentity.ErrInvalidUpload
	}

	data, err := readUploadObject(reader, sizeBytes)
	if err != nil {
		return nil, err
	}
	info, err := imageproc.Inspect(bytes.NewReader(data), imageproc.MaxOriginalBytes)
	if err != nil {
		return nil, err
	}
	if err := validateCompletedPreview(info); err != nil {
		return nil, err
	}

	if err := s.store.WriteObject(ctx, upload.Bucket, upload.ObjectKey, bytes.NewReader(data), int64(len(data)), imageproc.ContentTypeWebP); err != nil {
		return nil, err
	}
	return s.CompleteImageUpload(ctx, upload.UserID, upload.ID)
}

func (s *MediaService) VerifyCompletedUpload(ctx context.Context, userID string, uploadID string) error {
	uploadID = strings.TrimSpace(uploadID)
	if uploadID == "" {
		return nil
	}

	upload, err := s.repo.GetUploadForUser(ctx, uploadID, strings.TrimSpace(userID))
	if err != nil {
		return err
	}
	if upload.Status != mediaentity.UploadStatusCompleted {
		return mediaentity.ErrInvalidUpload
	}
	return nil
}

func (s *MediaService) OpenCompletedImage(ctx context.Context, uploadID string) (*mediaentity.Upload, io.ReadCloser, error) {
	uploadID = strings.TrimSpace(uploadID)
	if uploadID == "" {
		return nil, nil, mediaentity.ErrNotFound
	}

	upload, err := s.repo.GetUpload(ctx, uploadID)
	if err != nil {
		return nil, nil, err
	}
	if upload.Bucket != s.cfg.MediaBucket || upload.Status != mediaentity.UploadStatusCompleted || upload.ContentType != imageproc.ContentTypeWebP {
		return nil, nil, mediaentity.ErrNotFound
	}

	reader, err := s.store.ReadObject(ctx, upload.Bucket, upload.ObjectKey)
	if err != nil {
		return nil, nil, err
	}
	return upload, reader, nil
}

func (s *MediaService) DeleteObject(ctx context.Context, bucket string, objectKey string) error {
	bucket = strings.TrimSpace(bucket)
	objectKey = strings.TrimSpace(objectKey)
	if bucket == "" || objectKey == "" || bucket != s.cfg.MediaBucket {
		return mediaentity.ErrInvalidInput
	}
	return s.store.DeleteObject(ctx, bucket, objectKey)
}

func (s *MediaService) inspectObject(ctx context.Context, bucket string, objectKey string, maxBytes int64) (*imageproc.ImageInfo, error) {
	stat, err := s.store.StatObject(ctx, bucket, objectKey)
	if err != nil {
		return nil, err
	}
	if stat.Size <= 0 || stat.Size > maxBytes {
		return nil, imageproc.ErrInvalidSize
	}

	reader, err := s.store.ReadObject(ctx, bucket, objectKey)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	info, err := imageproc.Inspect(reader, maxBytes)
	if err != nil {
		return nil, err
	}
	return info, nil
}

func validateCompletedPreview(info *imageproc.ImageInfo) error {
	if err := imageproc.ValidateOptimizedCandidate(info.ContentType, info.SizeBytes, info.Width, info.Height); err != nil {
		return err
	}
	return nil
}

func readUploadObject(reader io.Reader, declaredSize int64) ([]byte, error) {
	if reader == nil {
		return nil, mediaentity.ErrInvalidInput
	}
	if declaredSize > imageproc.MaxOriginalBytes {
		return nil, imageproc.ErrInvalidSize
	}

	data, err := io.ReadAll(io.LimitReader(reader, imageproc.MaxOriginalBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || int64(len(data)) > imageproc.MaxOriginalBytes {
		return nil, imageproc.ErrInvalidSize
	}
	if declaredSize > 0 && declaredSize != int64(len(data)) {
		return nil, imageproc.ErrInvalidSize
	}
	return data, nil
}

func safeOriginalName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "image"
	}
	return filepath.Base(name)
}

func normalizedObjectPrefix(prefix string) (string, error) {
	switch strings.TrimSpace(prefix) {
	case "", ObjectPrefixMenuImages:
		return ObjectPrefixMenuImages, nil
	case ObjectPrefixQRaliasLogos:
		return ObjectPrefixQRaliasLogos, nil
	case ObjectPrefixQRaliasReceipts:
		return ObjectPrefixQRaliasReceipts, nil
	default:
		return "", mediaentity.ErrInvalidInput
	}
}

func IsInvalidUploadError(err error) bool {
	return errors.Is(err, mediaentity.ErrInvalidUpload) ||
		errors.Is(err, imageproc.ErrInvalidDimension) ||
		errors.Is(err, imageproc.ErrInvalidExtension) ||
		errors.Is(err, imageproc.ErrInvalidImage) ||
		errors.Is(err, imageproc.ErrInvalidSize) ||
		errors.Is(err, imageproc.ErrInvalidType)
}

func IsObjectStoreUnavailable(err error) bool {
	return errors.Is(err, objectstore.ErrUnavailable)
}
