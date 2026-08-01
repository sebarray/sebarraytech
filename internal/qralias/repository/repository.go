package repository

import (
	"context"
	"time"

	"github.com/sebarray/sebarraytech/internal/qralias/entity"
)

type Repository interface {
	CreatePage(ctx context.Context, page *entity.Page) error
	ListPagesByUser(ctx context.Context, userID string) ([]entity.Page, error)
	ListAllPages(ctx context.Context) ([]entity.Page, error)
	GetPageByIDForUser(ctx context.Context, pageID string, userID string) (*entity.Page, error)
	GetPageByPublicID(ctx context.Context, publicID string) (*entity.Page, error)
	UpdatePage(ctx context.Context, pageID string, userID string, title string, description string, whatsappPhone string) (*entity.Page, error)
	UpdatePageLogo(ctx context.Context, pageID string, userID string, logoUploadID string) (*entity.Page, error)
	DeletePage(ctx context.Context, pageID string, userID string) error
	CreateAlias(ctx context.Context, alias *entity.Alias) error
	ListAliasesByPageForUser(ctx context.Context, pageID string, userID string) ([]entity.Alias, error)
	UpdateAlias(ctx context.Context, pageID string, aliasID string, userID string, label string, copyValue string, deepLinkURL string, sortOrder int) (*entity.Alias, error)
	DeleteAlias(ctx context.Context, pageID string, aliasID string, userID string) error
	GetPublicPage(ctx context.Context, publicID string) (*entity.PublicPage, error)
	CreateReceipt(ctx context.Context, receipt *entity.Receipt) error
	GetReceipt(ctx context.Context, receiptID string) (*entity.Receipt, error)
	GetReceiptByUploadID(ctx context.Context, uploadID string) (*entity.Receipt, error)
	GetReceiptForUser(ctx context.Context, receiptID string, userID string) (*entity.Receipt, error)
	ListReceiptsByUser(ctx context.Context, userID string, now time.Time) ([]entity.Receipt, error)
	ListExpiredReceipts(ctx context.Context, now time.Time, limit int) ([]entity.Receipt, error)
	MarkReceiptDeleted(ctx context.Context, receiptID string, userID string, deletedAt time.Time) (*entity.Receipt, error)
}
