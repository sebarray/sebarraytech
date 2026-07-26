package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sebarray/sebarraytech/internal/media/entity"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) CreateUpload(ctx context.Context, upload *entity.Upload) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO media_uploads (
			id, user_id, bucket, object_key, content_type, size_bytes, width, height,
			original_name, original_size_bytes, status, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, upload.ID, upload.UserID, upload.Bucket, upload.ObjectKey, upload.ContentType, upload.SizeBytes, upload.Width, upload.Height,
		upload.OriginalName, upload.OriginalSizeBytes, upload.Status, upload.CreatedAt)
	return err
}

func (r *Repository) GetUpload(ctx context.Context, uploadID string) (*entity.Upload, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, user_id, bucket, object_key, content_type, size_bytes, width, height,
			original_name, original_size_bytes, status, created_at, completed_at
		FROM media_uploads
		WHERE id = $1
	`, uploadID)
	upload, err := scanUpload(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return upload, nil
}

func (r *Repository) GetUploadForUser(ctx context.Context, uploadID string, userID string) (*entity.Upload, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, user_id, bucket, object_key, content_type, size_bytes, width, height,
			original_name, original_size_bytes, status, created_at, completed_at
		FROM media_uploads
		WHERE id = $1 AND user_id = $2
	`, uploadID, userID)
	upload, err := scanUpload(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return upload, nil
}

func (r *Repository) CompleteUpload(ctx context.Context, upload *entity.Upload) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE media_uploads
		SET content_type = $4,
			size_bytes = $5,
			width = $6,
			height = $7,
			status = $8,
			completed_at = $9
		WHERE id = $1 AND user_id = $2 AND bucket = $3
	`, upload.ID, upload.UserID, upload.Bucket, upload.ContentType, upload.SizeBytes, upload.Width, upload.Height,
		upload.Status, upload.CompletedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return entity.ErrNotFound
	}
	return nil
}

type uploadScanner interface {
	Scan(dest ...any) error
}

func scanUpload(scanner uploadScanner) (*entity.Upload, error) {
	var upload entity.Upload
	var completedAt sql.NullTime
	if err := scanner.Scan(&upload.ID, &upload.UserID, &upload.Bucket, &upload.ObjectKey, &upload.ContentType,
		&upload.SizeBytes, &upload.Width, &upload.Height, &upload.OriginalName, &upload.OriginalSizeBytes,
		&upload.Status, &upload.CreatedAt, &completedAt); err != nil {
		return nil, err
	}
	if completedAt.Valid {
		upload.CompletedAt = &completedAt.Time
	}
	return &upload, nil
}
