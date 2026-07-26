package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sebarray/sebarraytech/internal/iam/entity"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) CreateUser(ctx context.Context, user *entity.User) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
	`, user.ID, user.Email, user.PasswordHash, user.CreatedAt, user.UpdatedAt)
	if isUniqueViolation(err) {
		return entity.ErrEmailInUse
	}
	return err
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	var user entity.User
	err := r.pool.QueryRow(ctx, `
		SELECT id, email, password_hash, created_at, updated_at
		FROM users
		WHERE lower(email) = lower($1)
	`, email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) GrantProductAccess(ctx context.Context, userID string, product entity.Product, role entity.Role) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO user_products (user_id, product, role)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, product) DO NOTHING
	`, userID, product, role)
	return err
}

func (r *Repository) GetProductAccess(ctx context.Context, userID string, product entity.Product) (*entity.UserProduct, error) {
	var access entity.UserProduct
	err := r.pool.QueryRow(ctx, `
		SELECT user_id, product, role, created_at
		FROM user_products
		WHERE user_id = $1 AND product = $2
	`, userID, product).Scan(&access.UserID, &access.Product, &access.Role, &access.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &access, nil
}

func (r *Repository) CreateSession(ctx context.Context, session *entity.Session) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO sessions (id, user_id, product, token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, session.ID, session.UserID, session.Product, session.TokenHash, session.ExpiresAt, session.CreatedAt)
	return err
}

func (r *Repository) GetAuthenticatedUserByTokenHash(ctx context.Context, tokenHash string, product entity.Product) (*entity.AuthenticatedUser, error) {
	var user entity.AuthenticatedUser
	err := r.pool.QueryRow(ctx, `
		SELECT u.id, u.email, up.product, up.role
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		JOIN user_products up ON up.user_id = u.id AND up.product = s.product
		WHERE s.token_hash = $1
		  AND s.product = $2
		  AND s.expires_at > now()
	`, tokenHash, product).Scan(&user.ID, &user.Email, &user.Product, &user.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrUnauthorized
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
