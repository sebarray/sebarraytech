package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sebarray/sebarraytech/internal/qralias/entity"
)

func TestCreatePage(t *testing.T) {
	repo := newFakeQRaliasRepo()
	svc := New(repo)
	svc.now = func() time.Time { return time.Unix(10, 0).UTC() }
	svc.newID = func() string { return "page-1" }
	svc.newPublicID = func() (string, error) { return "public-1", nil }

	page, err := svc.CreatePage(context.Background(), "user-1", "  Mi Alias  ", " Cobros ", " +5491132120111 ")
	if err != nil {
		t.Fatalf("CreatePage() error = %v", err)
	}

	if page.Title != "Mi Alias" || page.Description != "Cobros" || page.WhatsappPhone != "+5491132120111" || page.PublicID != "public-1" || !page.Active {
		t.Fatalf("page = %+v", page)
	}
}

func TestUpdatePage(t *testing.T) {
	repo := newFakeQRaliasRepo()
	svc := New(repo)

	repo.pages["page-1"] = entity.Page{ID: "page-1", UserID: "user-1", PublicID: "public-1", Title: "Alias", Active: true}

	page, err := svc.UpdatePage(context.Background(), "user-1", "page-1", "  Alias nuevo ", " Datos ", "+5491132120111")
	if err != nil {
		t.Fatalf("UpdatePage() error = %v", err)
	}
	if page.Title != "Alias nuevo" || page.Description != "Datos" || page.WhatsappPhone != "+5491132120111" {
		t.Fatalf("page = %+v", page)
	}

	_, err = svc.UpdatePage(context.Background(), "user-1", "page-1", "", "Datos", "+5491132120111")
	if !errors.Is(err, entity.ErrInvalidInput) {
		t.Fatalf("UpdatePage() error = %v, want ErrInvalidInput", err)
	}

	_, err = svc.UpdatePage(context.Background(), "user-1", "page-1", "Alias", "Datos", "telefono<script>")
	if !errors.Is(err, entity.ErrInvalidInput) {
		t.Fatalf("UpdatePage() error = %v, want ErrInvalidInput", err)
	}

	_, err = svc.UpdatePage(context.Background(), "user-1", "page-1", "Alias", "Datos", "+---()")
	if !errors.Is(err, entity.ErrInvalidInput) {
		t.Fatalf("UpdatePage() error = %v, want ErrInvalidInput", err)
	}
}

func TestAddAliasRequiresOwnedPage(t *testing.T) {
	repo := newFakeQRaliasRepo()
	svc := New(repo)
	svc.newID = func() string { return "alias-1" }

	_, err := svc.AddAlias(context.Background(), "user-1", "missing", "Alias", "alias.cuenta", "", 0)
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("AddAlias() error = %v, want ErrNotFound", err)
	}
}

func TestUpdatePageLogo(t *testing.T) {
	repo := newFakeQRaliasRepo()
	svc := New(repo)
	svc.now = func() time.Time { return time.Unix(20, 0).UTC() }

	repo.pages["page-1"] = entity.Page{ID: "page-1", UserID: "user-1", PublicID: "public-1", Title: "Alias", Active: true}

	page, err := svc.UpdatePageLogo(context.Background(), "user-1", "page-1", "upload-1")
	if err != nil {
		t.Fatalf("UpdatePageLogo() error = %v", err)
	}
	if page.LogoUploadID != "upload-1" {
		t.Fatalf("LogoUploadID = %q", page.LogoUploadID)
	}

	_, err = svc.UpdatePageLogo(context.Background(), "other-user", "page-1", "upload-2")
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("UpdatePageLogo() error = %v, want ErrNotFound", err)
	}
}

type fakeQRaliasRepo struct {
	pages   map[string]entity.Page
	aliases []entity.Alias
}

func newFakeQRaliasRepo() *fakeQRaliasRepo {
	return &fakeQRaliasRepo{pages: map[string]entity.Page{}}
}

func (r *fakeQRaliasRepo) CreatePage(_ context.Context, page *entity.Page) error {
	r.pages[page.ID] = *page
	return nil
}

func (r *fakeQRaliasRepo) ListPagesByUser(_ context.Context, userID string) ([]entity.Page, error) {
	pages := []entity.Page{}
	for _, page := range r.pages {
		if page.UserID == userID {
			pages = append(pages, page)
		}
	}
	return pages, nil
}

func (r *fakeQRaliasRepo) ListAllPages(_ context.Context) ([]entity.Page, error) {
	pages := []entity.Page{}
	for _, page := range r.pages {
		pages = append(pages, page)
	}
	return pages, nil
}

func (r *fakeQRaliasRepo) GetPageByIDForUser(_ context.Context, pageID string, userID string) (*entity.Page, error) {
	page, ok := r.pages[pageID]
	if !ok || page.UserID != userID {
		return nil, entity.ErrNotFound
	}
	return &page, nil
}

func (r *fakeQRaliasRepo) CreateAlias(_ context.Context, alias *entity.Alias) error {
	r.aliases = append(r.aliases, *alias)
	return nil
}

func (r *fakeQRaliasRepo) UpdatePage(_ context.Context, pageID string, userID string, title string, description string, whatsappPhone string) (*entity.Page, error) {
	page, ok := r.pages[pageID]
	if !ok || page.UserID != userID {
		return nil, entity.ErrNotFound
	}
	page.Title = title
	page.Description = description
	page.WhatsappPhone = whatsappPhone
	r.pages[pageID] = page
	return &page, nil
}

func (r *fakeQRaliasRepo) UpdatePageLogo(_ context.Context, pageID string, userID string, logoUploadID string) (*entity.Page, error) {
	page, ok := r.pages[pageID]
	if !ok || page.UserID != userID {
		return nil, entity.ErrNotFound
	}
	page.LogoUploadID = logoUploadID
	r.pages[pageID] = page
	return &page, nil
}

func (r *fakeQRaliasRepo) GetPublicPage(_ context.Context, publicID string) (*entity.PublicPage, error) {
	for _, page := range r.pages {
		if page.PublicID == publicID && page.Active {
			return &entity.PublicPage{Page: page, Aliases: r.aliases}, nil
		}
	}
	return nil, entity.ErrNotFound
}
