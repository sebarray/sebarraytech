package repository

import (
	"context"

	"github.com/sebarray/sebarraytech/internal/media/entity"
)

type Repository interface {
	CreateUpload(ctx context.Context, upload *entity.Upload) error
	GetUpload(ctx context.Context, uploadID string) (*entity.Upload, error)
	GetUploadForUser(ctx context.Context, uploadID string, userID string) (*entity.Upload, error)
	CompleteUpload(ctx context.Context, upload *entity.Upload) error
}
