package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sebarray/sebarraytech/internal/iam/entity"
	"github.com/sebarray/sebarraytech/internal/iam/repository"
	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Register(ctx context.Context, product entity.Product, email string, password string) (*entity.AuthToken, error)
	Login(ctx context.Context, product entity.Product, email string, password string) (*entity.AuthToken, error)
	Authenticate(ctx context.Context, product entity.Product, token string) (*entity.AuthenticatedUser, error)
}

type AuthService struct {
	repo      repository.Repository
	now       func() time.Time
	newID     func() string
	newSecret func() (string, error)
}

func New(repo repository.Repository) *AuthService {
	return &AuthService{
		repo:      repo,
		now:       time.Now,
		newID:     uuid.NewString,
		newSecret: newSecret,
	}
}

func (s *AuthService) Register(ctx context.Context, product entity.Product, email string, password string) (*entity.AuthToken, error) {
	email = normalizeEmail(email)
	if err := validateCredentials(product, email, password); err != nil {
		return nil, err
	}

	user, err := s.repo.GetUserByEmail(ctx, email)
	if errors.Is(err, entity.ErrNotFound) {
		passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}

		now := s.now()
		user = &entity.User{
			ID:           s.newID(),
			Email:        email,
			PasswordHash: string(passwordHash),
			CreatedAt:    now,
			UpdatedAt:    now,
		}

		if err := s.repo.CreateUser(ctx, user); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, entity.ErrEmailInUse
	}

	if err := s.repo.GrantProductAccess(ctx, user.ID, product, entity.RoleUser); err != nil {
		return nil, err
	}

	return s.issueToken(ctx, user, product, entity.RoleUser)
}

func (s *AuthService) Login(ctx context.Context, product entity.Product, email string, password string) (*entity.AuthToken, error) {
	email = normalizeEmail(email)
	if err := validateCredentials(product, email, password); err != nil {
		return nil, err
	}

	user, err := s.repo.GetUserByEmail(ctx, email)
	if errors.Is(err, entity.ErrNotFound) {
		return nil, entity.ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, entity.ErrInvalidCredentials
	}

	access, err := s.repo.GetProductAccess(ctx, user.ID, product)
	if errors.Is(err, entity.ErrNotFound) {
		return nil, entity.ErrForbidden
	}
	if err != nil {
		return nil, err
	}

	return s.issueToken(ctx, user, product, access.Role)
}

func (s *AuthService) Authenticate(ctx context.Context, product entity.Product, token string) (*entity.AuthenticatedUser, error) {
	if !product.Valid() || strings.TrimSpace(token) == "" {
		return nil, entity.ErrUnauthorized
	}

	return s.repo.GetAuthenticatedUserByTokenHash(ctx, hashToken(token), product)
}

func (s *AuthService) issueToken(ctx context.Context, user *entity.User, product entity.Product, role entity.Role) (*entity.AuthToken, error) {
	rawToken, err := s.newSecret()
	if err != nil {
		return nil, err
	}

	now := s.now()
	expiresAt := now.Add(30 * 24 * time.Hour)
	session := &entity.Session{
		ID:        s.newID(),
		UserID:    user.ID,
		Product:   product,
		TokenHash: hashToken(rawToken),
		ExpiresAt: expiresAt,
		CreatedAt: now,
	}

	if err := s.repo.CreateSession(ctx, session); err != nil {
		return nil, err
	}

	return &entity.AuthToken{
		Token:     rawToken,
		ExpiresAt: expiresAt,
		User: entity.AuthenticatedUser{
			ID:      user.ID,
			Email:   user.Email,
			Product: product,
			Role:    role,
		},
	}, nil
}

func validateCredentials(product entity.Product, email string, password string) error {
	if !product.Valid() {
		return entity.ErrInvalidProduct
	}
	if !strings.Contains(email, "@") || len(email) < 5 {
		return entity.ErrInvalidRequest
	}
	if len(password) < 8 {
		return entity.ErrInvalidRequest
	}
	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newSecret() (string, error) {
	data := make([]byte, 32)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}
