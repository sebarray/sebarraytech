package repository

import (
	"context"

	"github.com/sebarray/sebarraytech/internal/iam/entity"
)

type Repository interface {
	CreateUser(ctx context.Context, user *entity.User) error
	GetUserByEmail(ctx context.Context, email string) (*entity.User, error)
	GrantProductAccess(ctx context.Context, userID string, product entity.Product, role entity.Role) error
	GetProductAccess(ctx context.Context, userID string, product entity.Product) (*entity.UserProduct, error)
	CreateSession(ctx context.Context, session *entity.Session) error
	GetAuthenticatedUserByTokenHash(ctx context.Context, tokenHash string, product entity.Product) (*entity.AuthenticatedUser, error)
}
