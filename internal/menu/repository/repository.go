package repository

import (
	"context"

	"github.com/sebarray/sebarraytech/internal/menu/entity"
)

type Repository interface {
	CreateStore(ctx context.Context, store *entity.Store) error
	ListStoresByUser(ctx context.Context, userID string) ([]entity.Store, error)
	ListAllStores(ctx context.Context) ([]entity.Store, error)
	GetStoreByIDForUser(ctx context.Context, storeID string, userID string) (*entity.Store, error)
	UpdateStoreSettings(ctx context.Context, store *entity.Store, userID string) error
	DeleteStore(ctx context.Context, storeID string, userID string) error
	CreateCategory(ctx context.Context, category *entity.Category) error
	ListCategoriesByStoreForUser(ctx context.Context, storeID string, userID string) ([]entity.Category, error)
	GetCategoryByIDForStoreForUser(ctx context.Context, categoryID string, storeID string, userID string) (*entity.Category, error)
	DeleteCategory(ctx context.Context, categoryID string, userID string) error
	CreateItem(ctx context.Context, item *entity.Item) error
	ListItemsByStoreForUser(ctx context.Context, storeID string, userID string) ([]entity.Item, error)
	UpdateItem(ctx context.Context, item *entity.Item, userID string) error
	DeleteItem(ctx context.Context, itemID string, userID string) error
	CreateEmployee(ctx context.Context, employee *entity.Employee) error
	ListEmployeesByOwner(ctx context.Context, ownerUserID string) ([]entity.Employee, error)
	GetEmployeeByUsername(ctx context.Context, username string) (*entity.Employee, error)
	CreateEmployeeSession(ctx context.Context, session *entity.EmployeeSession) error
	GetEmployeeByTokenHash(ctx context.Context, tokenHash string) (*entity.Employee, error)
	GetPublicMenu(ctx context.Context, publicID string) (*entity.PublicMenu, error)
}
