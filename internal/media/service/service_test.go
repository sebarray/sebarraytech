package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"testing"
	"time"

	mediaentity "github.com/sebarray/sebarraytech/internal/media/entity"
	"github.com/sebarray/sebarraytech/internal/platform/imageproc"
	"github.com/sebarray/sebarraytech/internal/platform/objectstore"
)

func TestUploadImageObjectStoresAndCompletes(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	svc := New(repo, store, Config{MediaBucket: "media"})
	svc.newID = func() string { return "upload-1" }

	webp := tinyWebP(t)
	presigned, err := svc.CreateImageUpload(ctx, "user-1", ImageUploadRequest{
		OriginalName:      "receipt.webp",
		OriginalSizeBytes: int64(len(webp)),
		SizeBytes:         int64(len(webp)),
		Width:             1,
		Height:            1,
		ObjectPrefix:      ObjectPrefixQRaliasReceipts,
	})
	if err != nil {
		t.Fatalf("CreateImageUpload() error = %v", err)
	}

	upload, err := svc.UploadImageObject(ctx, "user-1", presigned.Upload.ID, bytes.NewReader(webp), int64(len(webp)))
	if err != nil {
		t.Fatalf("UploadImageObject() error = %v", err)
	}

	if upload.Status != mediaentity.UploadStatusCompleted {
		t.Fatalf("upload status = %s, want completed", upload.Status)
	}
	if upload.ContentType != imageproc.ContentTypeWebP || upload.Width != 1 || upload.Height != 1 {
		t.Fatalf("upload metadata = %+v", upload)
	}
	if _, ok := store.objects[presigned.Upload.ObjectKey]; !ok {
		t.Fatalf("stored object %q not found", presigned.Upload.ObjectKey)
	}
}

func TestUploadImageObjectRejectsInvalidBody(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	store := newFakeStore()
	svc := New(repo, store, Config{MediaBucket: "media"})
	svc.newID = func() string { return "upload-1" }

	_, err := svc.CreateImageUpload(ctx, "user-1", ImageUploadRequest{
		OriginalName:      "receipt.webp",
		OriginalSizeBytes: 42,
		SizeBytes:         42,
		Width:             1,
		Height:            1,
		ObjectPrefix:      ObjectPrefixQRaliasReceipts,
	})
	if err != nil {
		t.Fatalf("CreateImageUpload() error = %v", err)
	}

	_, err = svc.UploadImageObject(ctx, "user-1", "upload-1", bytes.NewBufferString("not-webp"), int64(len("not-webp")))
	if !errors.Is(err, imageproc.ErrInvalidType) {
		t.Fatalf("UploadImageObject() error = %v, want ErrInvalidType", err)
	}
	if len(store.objects) != 0 {
		t.Fatalf("invalid body was stored: %v", store.objects)
	}
}

func tinyWebP(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA")
	if err != nil {
		t.Fatalf("decode tiny webp: %v", err)
	}
	return data
}

type fakeRepo struct {
	uploads map[string]mediaentity.Upload
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{uploads: map[string]mediaentity.Upload{}}
}

func (r *fakeRepo) CreateUpload(_ context.Context, upload *mediaentity.Upload) error {
	r.uploads[upload.ID] = *upload
	return nil
}

func (r *fakeRepo) GetUpload(_ context.Context, uploadID string) (*mediaentity.Upload, error) {
	upload, ok := r.uploads[uploadID]
	if !ok {
		return nil, mediaentity.ErrNotFound
	}
	return &upload, nil
}

func (r *fakeRepo) GetUploadForUser(_ context.Context, uploadID string, userID string) (*mediaentity.Upload, error) {
	upload, ok := r.uploads[uploadID]
	if !ok || upload.UserID != userID {
		return nil, mediaentity.ErrNotFound
	}
	return &upload, nil
}

func (r *fakeRepo) CompleteUpload(_ context.Context, upload *mediaentity.Upload) error {
	if _, ok := r.uploads[upload.ID]; !ok {
		return mediaentity.ErrNotFound
	}
	r.uploads[upload.ID] = *upload
	return nil
}

type fakeStore struct {
	objects map[string][]byte
}

func newFakeStore() *fakeStore {
	return &fakeStore{objects: map[string][]byte{}}
}

func (s *fakeStore) PresignedPutURL(_ context.Context, bucket string, objectKey string, _ time.Duration) (string, error) {
	return "http://localhost:9000/" + bucket + "/" + objectKey, nil
}

func (s *fakeStore) WriteObject(_ context.Context, _ string, objectKey string, reader io.Reader, _ int64, _ string) error {
	data, err := io.ReadAll(reader)
	if err != nil {
		return err
	}
	s.objects[objectKey] = data
	return nil
}

func (s *fakeStore) StatObject(_ context.Context, _ string, objectKey string) (*objectstore.ObjectInfo, error) {
	data, ok := s.objects[objectKey]
	if !ok {
		return nil, mediaentity.ErrNotFound
	}
	return &objectstore.ObjectInfo{Size: int64(len(data)), ContentType: imageproc.ContentTypeWebP}, nil
}

func (s *fakeStore) ReadObject(_ context.Context, _ string, objectKey string) (io.ReadCloser, error) {
	data, ok := s.objects[objectKey]
	if !ok {
		return nil, mediaentity.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (s *fakeStore) DeleteObject(_ context.Context, _ string, objectKey string) error {
	delete(s.objects, objectKey)
	return nil
}
