package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sebarray/sebarraytech/internal/qralias/entity"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) CreatePage(ctx context.Context, page *entity.Page) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO qralias_pages (id, user_id, public_id, title, description, whatsapp_phone, active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, page.ID, page.UserID, page.PublicID, page.Title, page.Description, page.WhatsappPhone, page.Active, page.CreatedAt, page.UpdatedAt)
	return err
}

func (r *Repository) ListPagesByUser(ctx context.Context, userID string) ([]entity.Page, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, public_id, title, description, whatsapp_phone, COALESCE(logo_upload_id::text, ''), active, created_at, updated_at
		FROM qralias_pages
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanPages(rows)
}

func (r *Repository) ListAllPages(ctx context.Context) ([]entity.Page, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, public_id, title, description, whatsapp_phone, COALESCE(logo_upload_id::text, ''), active, created_at, updated_at
		FROM qralias_pages
		ORDER BY created_at DESC
		LIMIT 200
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanPages(rows)
}

func (r *Repository) GetPageByIDForUser(ctx context.Context, pageID string, userID string) (*entity.Page, error) {
	var page entity.Page
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, public_id, title, description, whatsapp_phone, COALESCE(logo_upload_id::text, ''), active, created_at, updated_at
		FROM qralias_pages
		WHERE id = $1 AND user_id = $2
	`, pageID, userID).Scan(&page.ID, &page.UserID, &page.PublicID, &page.Title, &page.Description, &page.WhatsappPhone, &page.LogoUploadID, &page.Active, &page.CreatedAt, &page.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &page, nil
}

func (r *Repository) UpdatePage(ctx context.Context, pageID string, userID string, title string, description string, whatsappPhone string) (*entity.Page, error) {
	var page entity.Page
	err := r.pool.QueryRow(ctx, `
		UPDATE qralias_pages
		SET title = $3,
			description = $4,
			whatsapp_phone = $5,
			updated_at = now()
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, public_id, title, description, whatsapp_phone, COALESCE(logo_upload_id::text, ''), active, created_at, updated_at
	`, pageID, userID, title, description, whatsappPhone).Scan(&page.ID, &page.UserID, &page.PublicID, &page.Title, &page.Description, &page.WhatsappPhone, &page.LogoUploadID, &page.Active, &page.CreatedAt, &page.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &page, nil
}

func (r *Repository) UpdatePageLogo(ctx context.Context, pageID string, userID string, logoUploadID string) (*entity.Page, error) {
	var page entity.Page
	err := r.pool.QueryRow(ctx, `
		UPDATE qralias_pages
		SET logo_upload_id = $3,
			updated_at = now()
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, public_id, title, description, whatsapp_phone, COALESCE(logo_upload_id::text, ''), active, created_at, updated_at
	`, pageID, userID, nullableString(logoUploadID)).Scan(&page.ID, &page.UserID, &page.PublicID, &page.Title, &page.Description, &page.WhatsappPhone, &page.LogoUploadID, &page.Active, &page.CreatedAt, &page.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &page, nil
}

func (r *Repository) CreateAlias(ctx context.Context, alias *entity.Alias) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO qralias_aliases (id, page_id, label, copy_value, deep_link_url, sort_order, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, alias.ID, alias.PageID, alias.Label, alias.CopyValue, alias.DeepLinkURL, alias.SortOrder, alias.CreatedAt)
	return err
}

func (r *Repository) GetPublicPage(ctx context.Context, publicID string) (*entity.PublicPage, error) {
	var page entity.Page
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, public_id, title, description, whatsapp_phone, COALESCE(logo_upload_id::text, ''), active, created_at, updated_at
		FROM qralias_pages
		WHERE public_id = $1 AND active = true
	`, publicID).Scan(&page.ID, &page.UserID, &page.PublicID, &page.Title, &page.Description, &page.WhatsappPhone, &page.LogoUploadID, &page.Active, &page.CreatedAt, &page.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, page_id, label, copy_value, deep_link_url, sort_order, created_at
		FROM qralias_aliases
		WHERE page_id = $1
		ORDER BY sort_order ASC, created_at ASC
	`, page.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	aliases := []entity.Alias{}
	for rows.Next() {
		var alias entity.Alias
		if err := rows.Scan(&alias.ID, &alias.PageID, &alias.Label, &alias.CopyValue, &alias.DeepLinkURL, &alias.SortOrder, &alias.CreatedAt); err != nil {
			return nil, err
		}
		aliases = append(aliases, alias)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &entity.PublicPage{Page: page, Aliases: aliases}, nil
}

func scanPages(rows pgx.Rows) ([]entity.Page, error) {
	pages := []entity.Page{}
	for rows.Next() {
		var page entity.Page
		if err := rows.Scan(&page.ID, &page.UserID, &page.PublicID, &page.Title, &page.Description, &page.WhatsappPhone, &page.LogoUploadID, &page.Active, &page.CreatedAt, &page.UpdatedAt); err != nil {
			return nil, err
		}
		pages = append(pages, page)
	}
	return pages, rows.Err()
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
