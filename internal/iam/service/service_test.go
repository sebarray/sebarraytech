package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sebarray/sebarraytech/internal/iam/entity"
)

func TestRegisterCreatesUserAccessAndSession(t *testing.T) {
	repo := newFakeRepo()
	svc := New(repo)
	svc.now = func() time.Time { return time.Unix(10, 0).UTC() }
	svc.newID = idSequence()
	svc.newSecret = func() (string, error) { return "raw-token", nil }

	token, err := svc.Register(context.Background(), entity.ProductQRalias, "USER@example.com", "password123")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	if token.Token != "raw-token" {
		t.Fatalf("token = %q", token.Token)
	}
	if token.User.Email != "user@example.com" {
		t.Fatalf("email = %q", token.User.Email)
	}
	if token.User.Product != entity.ProductQRalias {
		t.Fatalf("product = %q", token.User.Product)
	}

	user, err := svc.Authenticate(context.Background(), entity.ProductQRalias, "raw-token")
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if user.Email != "user@example.com" {
		t.Fatalf("authenticated email = %q", user.Email)
	}
}

func TestLoginRequiresProductAccess(t *testing.T) {
	repo := newFakeRepo()
	svc := New(repo)
	svc.newID = idSequence()
	svc.newSecret = func() (string, error) { return "raw-token", nil }

	if _, err := svc.Register(context.Background(), entity.ProductQRalias, "user@example.com", "password123"); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	_, err := svc.Login(context.Background(), entity.ProductMenu, "user@example.com", "password123")
	if !errors.Is(err, entity.ErrForbidden) {
		t.Fatalf("Login() error = %v, want ErrForbidden", err)
	}
}

type fakeRepo struct {
	users    map[string]*entity.User
	access   map[string]*entity.UserProduct
	sessions map[string]*entity.Session
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		users:    map[string]*entity.User{},
		access:   map[string]*entity.UserProduct{},
		sessions: map[string]*entity.Session{},
	}
}

func (r *fakeRepo) CreateUser(_ context.Context, user *entity.User) error {
	key := strings.ToLower(user.Email)
	if _, ok := r.users[key]; ok {
		return entity.ErrEmailInUse
	}
	copy := *user
	r.users[key] = &copy
	return nil
}

func (r *fakeRepo) GetUserByEmail(_ context.Context, email string) (*entity.User, error) {
	user, ok := r.users[strings.ToLower(email)]
	if !ok {
		return nil, entity.ErrNotFound
	}
	copy := *user
	return &copy, nil
}

func (r *fakeRepo) GrantProductAccess(_ context.Context, userID string, product entity.Product, role entity.Role) error {
	key := userID + ":" + string(product)
	r.access[key] = &entity.UserProduct{UserID: userID, Product: product, Role: role}
	return nil
}

func (r *fakeRepo) GetProductAccess(_ context.Context, userID string, product entity.Product) (*entity.UserProduct, error) {
	access, ok := r.access[userID+":"+string(product)]
	if !ok {
		return nil, entity.ErrNotFound
	}
	copy := *access
	return &copy, nil
}

func (r *fakeRepo) CreateSession(_ context.Context, session *entity.Session) error {
	copy := *session
	r.sessions[session.TokenHash] = &copy
	return nil
}

func (r *fakeRepo) GetAuthenticatedUserByTokenHash(_ context.Context, tokenHash string, product entity.Product) (*entity.AuthenticatedUser, error) {
	session, ok := r.sessions[tokenHash]
	if !ok || session.Product != product {
		return nil, entity.ErrUnauthorized
	}

	var user *entity.User
	for _, candidate := range r.users {
		if candidate.ID == session.UserID {
			user = candidate
			break
		}
	}
	if user == nil {
		return nil, entity.ErrUnauthorized
	}

	access, ok := r.access[user.ID+":"+string(product)]
	if !ok {
		return nil, entity.ErrUnauthorized
	}

	return &entity.AuthenticatedUser{ID: user.ID, Email: user.Email, Product: product, Role: access.Role}, nil
}

func idSequence() func() string {
	next := 0
	return func() string {
		next++
		return "id-" + string(rune('0'+next))
	}
}
