package repository

import (
	"context"

	"github.com/sebarray/sebarraytech/internal/qralias/entity"
)

type Repository interface {
	CreatePage(ctx context.Context, page *entity.Page) error
	ListPagesByUser(ctx context.Context, userID string) ([]entity.Page, error)
	ListAllPages(ctx context.Context) ([]entity.Page, error)
	GetPageByIDForUser(ctx context.Context, pageID string, userID string) (*entity.Page, error)
	UpdatePage(ctx context.Context, pageID string, userID string, title string, description string, whatsappPhone string) (*entity.Page, error)
	UpdatePageLogo(ctx context.Context, pageID string, userID string, logoUploadID string) (*entity.Page, error)
	CreateAlias(ctx context.Context, alias *entity.Alias) error
	GetPublicPage(ctx context.Context, publicID string) (*entity.PublicPage, error)
}
