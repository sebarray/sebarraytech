package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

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

func (r *Repository) GetPageByPublicID(ctx context.Context, publicID string) (*entity.Page, error) {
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

func (r *Repository) DeletePage(ctx context.Context, pageID string, userID string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM qralias_pages
		WHERE id = $1 AND user_id = $2
	`, pageID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return entity.ErrNotFound
	}
	return nil
}

func (r *Repository) CreateAlias(ctx context.Context, alias *entity.Alias) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO qralias_aliases (id, page_id, label, copy_value, deep_link_url, sort_order, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, alias.ID, alias.PageID, alias.Label, alias.CopyValue, alias.DeepLinkURL, alias.SortOrder, alias.CreatedAt)
	return err
}

func (r *Repository) ListAliasesByPageForUser(ctx context.Context, pageID string, userID string) ([]entity.Alias, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT qa.id, qa.page_id, qa.label, qa.copy_value, qa.deep_link_url, qa.sort_order, qa.created_at
		FROM qralias_aliases qa
		INNER JOIN qralias_pages qp ON qp.id = qa.page_id
		WHERE qa.page_id = $1 AND qp.user_id = $2
		ORDER BY qa.sort_order ASC, qa.created_at ASC
	`, pageID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanAliases(rows)
}

func (r *Repository) UpdateAlias(ctx context.Context, pageID string, aliasID string, userID string, label string, copyValue string, deepLinkURL string, sortOrder int) (*entity.Alias, error) {
	var alias entity.Alias
	err := r.pool.QueryRow(ctx, `
		UPDATE qralias_aliases qa
		SET label = $4,
			copy_value = $5,
			deep_link_url = $6,
			sort_order = $7
		FROM qralias_pages qp
		WHERE qa.id = $1
			AND qa.page_id = $2
			AND qa.page_id = qp.id
			AND qp.user_id = $3
		RETURNING qa.id, qa.page_id, qa.label, qa.copy_value, qa.deep_link_url, qa.sort_order, qa.created_at
	`, aliasID, pageID, userID, label, copyValue, deepLinkURL, sortOrder).Scan(&alias.ID, &alias.PageID, &alias.Label, &alias.CopyValue, &alias.DeepLinkURL, &alias.SortOrder, &alias.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &alias, nil
}

func (r *Repository) DeleteAlias(ctx context.Context, pageID string, aliasID string, userID string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM qralias_aliases qa
		USING qralias_pages qp
		WHERE qa.id = $1
			AND qa.page_id = $2
			AND qa.page_id = qp.id
			AND qp.user_id = $3
	`, aliasID, pageID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return entity.ErrNotFound
	}
	return nil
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

func (r *Repository) CreateReceipt(ctx context.Context, receipt *entity.Receipt) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO qralias_receipts (id, page_id, user_id, upload_id, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, receipt.ID, receipt.PageID, receipt.UserID, receipt.UploadID, receipt.CreatedAt, receipt.ExpiresAt)
	return err
}

func (r *Repository) GetReceipt(ctx context.Context, receiptID string) (*entity.Receipt, error) {
	row := r.pool.QueryRow(ctx, receiptSelectSQL+`
		WHERE r.id = $1
	`, receiptID)
	return scanReceiptRow(row)
}

func (r *Repository) GetReceiptByUploadID(ctx context.Context, uploadID string) (*entity.Receipt, error) {
	row := r.pool.QueryRow(ctx, receiptSelectSQL+`
		WHERE r.upload_id = $1
	`, uploadID)
	return scanReceiptRow(row)
}

func (r *Repository) GetReceiptForUser(ctx context.Context, receiptID string, userID string) (*entity.Receipt, error) {
	row := r.pool.QueryRow(ctx, receiptSelectSQL+`
		WHERE r.id = $1 AND r.user_id = $2
	`, receiptID, userID)
	return scanReceiptRow(row)
}

func (r *Repository) ListReceiptsByUser(ctx context.Context, userID string, now time.Time) ([]entity.Receipt, error) {
	rows, err := r.pool.Query(ctx, receiptSelectSQL+`
		WHERE r.user_id = $1
		  AND r.deleted_at IS NULL
		  AND r.expires_at > $2
		ORDER BY r.created_at DESC
		LIMIT 200
	`, userID, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanReceiptRows(rows)
}

func (r *Repository) ListExpiredReceipts(ctx context.Context, now time.Time, limit int) ([]entity.Receipt, error) {
	rows, err := r.pool.Query(ctx, receiptSelectSQL+`
		WHERE r.deleted_at IS NULL
		  AND r.expires_at <= $1
		ORDER BY r.expires_at ASC
		LIMIT $2
	`, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanReceiptRows(rows)
}

func (r *Repository) MarkReceiptDeleted(ctx context.Context, receiptID string, userID string, deletedAt time.Time) (*entity.Receipt, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE qralias_receipts
		SET deleted_at = COALESCE(deleted_at, $3)
		WHERE id = $1 AND user_id = $2
	`, receiptID, userID, deletedAt)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, entity.ErrNotFound
	}
	return r.GetReceiptForUser(ctx, receiptID, userID)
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

func scanAliases(rows pgx.Rows) ([]entity.Alias, error) {
	aliases := []entity.Alias{}
	for rows.Next() {
		var alias entity.Alias
		if err := rows.Scan(&alias.ID, &alias.PageID, &alias.Label, &alias.CopyValue, &alias.DeepLinkURL, &alias.SortOrder, &alias.CreatedAt); err != nil {
			return nil, err
		}
		aliases = append(aliases, alias)
	}
	return aliases, rows.Err()
}

const receiptSelectSQL = `
	SELECT
		r.id,
		r.page_id,
		p.public_id,
		p.title,
		r.user_id,
		r.upload_id,
		u.bucket,
		u.object_key,
		u.content_type,
		u.size_bytes,
		u.width,
		u.height,
		u.original_name,
		r.created_at,
		r.expires_at,
		r.deleted_at
	FROM qralias_receipts r
	JOIN qralias_pages p ON p.id = r.page_id
	JOIN media_uploads u ON u.id = r.upload_id
`

type receiptScanner interface {
	Scan(dest ...any) error
}

func scanReceiptRow(scanner receiptScanner) (*entity.Receipt, error) {
	var receipt entity.Receipt
	var deletedAt sql.NullTime
	if err := scanner.Scan(
		&receipt.ID,
		&receipt.PageID,
		&receipt.PagePublicID,
		&receipt.PageTitle,
		&receipt.UserID,
		&receipt.UploadID,
		&receipt.Bucket,
		&receipt.ObjectKey,
		&receipt.ContentType,
		&receipt.SizeBytes,
		&receipt.Width,
		&receipt.Height,
		&receipt.OriginalName,
		&receipt.CreatedAt,
		&receipt.ExpiresAt,
		&deletedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, entity.ErrNotFound
		}
		return nil, err
	}
	if deletedAt.Valid {
		receipt.DeletedAt = &deletedAt.Time
	}
	return &receipt, nil
}

func scanReceiptRows(rows pgx.Rows) ([]entity.Receipt, error) {
	receipts := []entity.Receipt{}
	for rows.Next() {
		receipt, err := scanReceiptRow(rows)
		if err != nil {
			return nil, err
		}
		receipts = append(receipts, *receipt)
	}
	return receipts, rows.Err()
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
