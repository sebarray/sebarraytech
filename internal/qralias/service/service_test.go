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

	page, err := svc.CreatePage(context.Background(), "user-1", "  Mi Alias  ", " Cobros ", " +5491100000000 ")
	if err != nil {
		t.Fatalf("CreatePage() error = %v", err)
	}

	if page.Title != "Mi Alias" || page.Description != "Cobros" || page.WhatsappPhone != "+5491100000000" || page.PublicID != "public-1" || !page.Active {
		t.Fatalf("page = %+v", page)
	}
}

func TestUpdatePage(t *testing.T) {
	repo := newFakeQRaliasRepo()
	svc := New(repo)

	repo.pages["page-1"] = entity.Page{ID: "page-1", UserID: "user-1", PublicID: "public-1", Title: "Alias", Active: true}

	page, err := svc.UpdatePage(context.Background(), "user-1", "page-1", "  Alias nuevo ", " Datos ", "+5491100000000")
	if err != nil {
		t.Fatalf("UpdatePage() error = %v", err)
	}
	if page.Title != "Alias nuevo" || page.Description != "Datos" || page.WhatsappPhone != "+5491100000000" {
		t.Fatalf("page = %+v", page)
	}

	_, err = svc.UpdatePage(context.Background(), "user-1", "page-1", "", "Datos", "+5491100000000")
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

func TestDeletePage(t *testing.T) {
	repo := newFakeQRaliasRepo()
	svc := New(repo)

	repo.pages["page-1"] = entity.Page{ID: "page-1", UserID: "user-1", PublicID: "public-1", Title: "Alias", Active: true}
	repo.pages["page-2"] = entity.Page{ID: "page-2", UserID: "user-2", PublicID: "public-2", Title: "Otro", Active: true}
	repo.aliases = []entity.Alias{
		{ID: "alias-1", PageID: "page-1", Label: "MP", CopyValue: "alias.mp"},
		{ID: "alias-2", PageID: "page-2", Label: "Banco", CopyValue: "alias.banco"},
	}

	if err := svc.DeletePage(context.Background(), "user-1", "page-1"); err != nil {
		t.Fatalf("DeletePage() error = %v", err)
	}
	if _, ok := repo.pages["page-1"]; ok {
		t.Fatal("page-1 was not deleted")
	}
	if len(repo.aliases) != 1 || repo.aliases[0].ID != "alias-2" {
		t.Fatalf("aliases = %+v, want only alias-2", repo.aliases)
	}

	err := svc.DeletePage(context.Background(), "user-1", "page-2")
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("DeletePage() error = %v, want ErrNotFound", err)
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

func TestListUpdateAndDeleteAliases(t *testing.T) {
	repo := newFakeQRaliasRepo()
	svc := New(repo)

	repo.pages["page-1"] = entity.Page{ID: "page-1", UserID: "user-1", PublicID: "public-1", Title: "Alias", Active: true}
	repo.pages["page-2"] = entity.Page{ID: "page-2", UserID: "user-2", PublicID: "public-2", Title: "Otro", Active: true}
	repo.aliases = []entity.Alias{
		{ID: "alias-1", PageID: "page-1", Label: "MP", CopyValue: "alias.mp", SortOrder: 1},
		{ID: "alias-2", PageID: "page-2", Label: "Banco", CopyValue: "alias.banco", SortOrder: 1},
	}

	aliases, err := svc.ListAliases(context.Background(), "user-1", "page-1")
	if err != nil {
		t.Fatalf("ListAliases() error = %v", err)
	}
	if len(aliases) != 1 || aliases[0].ID != "alias-1" {
		t.Fatalf("aliases = %+v, want alias-1", aliases)
	}

	alias, err := svc.UpdateAlias(context.Background(), "user-1", "page-1", "alias-1", "  Mercado Pago ", " nuevo.alias ", " https://mp.example/pay ", 3)
	if err != nil {
		t.Fatalf("UpdateAlias() error = %v", err)
	}
	if alias.Label != "Mercado Pago" || alias.CopyValue != "nuevo.alias" || alias.DeepLinkURL != "https://mp.example/pay" || alias.SortOrder != 3 {
		t.Fatalf("alias = %+v", alias)
	}

	_, err = svc.UpdateAlias(context.Background(), "user-1", "page-1", "alias-1", "", "nuevo.alias", "", 0)
	if !errors.Is(err, entity.ErrInvalidInput) {
		t.Fatalf("UpdateAlias() error = %v, want ErrInvalidInput", err)
	}

	_, err = svc.UpdateAlias(context.Background(), "user-1", "page-2", "alias-2", "Banco", "alias.banco", "", 0)
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("UpdateAlias() error = %v, want ErrNotFound", err)
	}

	if err := svc.DeleteAlias(context.Background(), "user-1", "page-1", "alias-1"); err != nil {
		t.Fatalf("DeleteAlias() error = %v", err)
	}
	aliases, err = svc.ListAliases(context.Background(), "user-1", "page-1")
	if err != nil {
		t.Fatalf("ListAliases() error = %v", err)
	}
	if len(aliases) != 0 {
		t.Fatalf("aliases = %+v, want empty", aliases)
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

func TestCreateReceiptExpiresInFiveHours(t *testing.T) {
	repo := newFakeQRaliasRepo()
	svc := New(repo)
	now := time.Unix(100, 0).UTC()
	svc.now = func() time.Time { return now }
	svc.newID = func() string { return "receipt-1" }

	repo.pages["page-1"] = entity.Page{ID: "page-1", UserID: "user-1", PublicID: "public-1", Title: "Alias", Active: true}

	receipt, err := svc.CreateReceipt(context.Background(), "user-1", "page-1", "upload-1")
	if err != nil {
		t.Fatalf("CreateReceipt() error = %v", err)
	}

	if receipt.ID != "receipt-1" || receipt.UploadID != "upload-1" || receipt.PageID != "page-1" {
		t.Fatalf("receipt = %+v", receipt)
	}
	if !receipt.ExpiresAt.Equal(now.Add(5 * time.Hour)) {
		t.Fatalf("ExpiresAt = %s, want %s", receipt.ExpiresAt, now.Add(5*time.Hour))
	}
}

func TestDeleteReceiptDeletesObjectAndMarksDeleted(t *testing.T) {
	repo := newFakeQRaliasRepo()
	objects := &fakeObjectDeleter{}
	svc := New(repo, objects)
	now := time.Unix(200, 0).UTC()
	svc.now = func() time.Time { return now }

	repo.receipts["receipt-1"] = entity.Receipt{
		ID:        "receipt-1",
		UserID:    "user-1",
		PageID:    "page-1",
		UploadID:  "upload-1",
		Bucket:    "menu-media",
		ObjectKey: "qralias-receipts/user-1/upload-1/image.webp",
		ExpiresAt: now.Add(time.Hour),
	}

	receipt, err := svc.DeleteReceipt(context.Background(), "user-1", "receipt-1")
	if err != nil {
		t.Fatalf("DeleteReceipt() error = %v", err)
	}

	if receipt.DeletedAt == nil || !receipt.DeletedAt.Equal(now) {
		t.Fatalf("DeletedAt = %+v, want %s", receipt.DeletedAt, now)
	}
	if objects.deletedKey != "qralias-receipts/user-1/upload-1/image.webp" {
		t.Fatalf("deletedKey = %q", objects.deletedKey)
	}
}

type fakeQRaliasRepo struct {
	pages    map[string]entity.Page
	aliases  []entity.Alias
	receipts map[string]entity.Receipt
}

func newFakeQRaliasRepo() *fakeQRaliasRepo {
	return &fakeQRaliasRepo{
		pages:    map[string]entity.Page{},
		receipts: map[string]entity.Receipt{},
	}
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

func (r *fakeQRaliasRepo) GetPageByPublicID(_ context.Context, publicID string) (*entity.Page, error) {
	for _, page := range r.pages {
		if page.PublicID == publicID && page.Active {
			return &page, nil
		}
	}
	return nil, entity.ErrNotFound
}

func (r *fakeQRaliasRepo) CreateAlias(_ context.Context, alias *entity.Alias) error {
	r.aliases = append(r.aliases, *alias)
	return nil
}

func (r *fakeQRaliasRepo) ListAliasesByPageForUser(_ context.Context, pageID string, userID string) ([]entity.Alias, error) {
	if _, err := r.GetPageByIDForUser(context.Background(), pageID, userID); err != nil {
		return nil, err
	}
	aliases := []entity.Alias{}
	for _, alias := range r.aliases {
		if alias.PageID == pageID {
			aliases = append(aliases, alias)
		}
	}
	return aliases, nil
}

func (r *fakeQRaliasRepo) UpdateAlias(_ context.Context, pageID string, aliasID string, userID string, label string, copyValue string, deepLinkURL string, sortOrder int) (*entity.Alias, error) {
	if _, err := r.GetPageByIDForUser(context.Background(), pageID, userID); err != nil {
		return nil, err
	}
	for i := range r.aliases {
		if r.aliases[i].ID == aliasID && r.aliases[i].PageID == pageID {
			r.aliases[i].Label = label
			r.aliases[i].CopyValue = copyValue
			r.aliases[i].DeepLinkURL = deepLinkURL
			r.aliases[i].SortOrder = sortOrder
			return &r.aliases[i], nil
		}
	}
	return nil, entity.ErrNotFound
}

func (r *fakeQRaliasRepo) DeleteAlias(_ context.Context, pageID string, aliasID string, userID string) error {
	if _, err := r.GetPageByIDForUser(context.Background(), pageID, userID); err != nil {
		return err
	}
	for i := range r.aliases {
		if r.aliases[i].ID == aliasID && r.aliases[i].PageID == pageID {
			r.aliases = append(r.aliases[:i], r.aliases[i+1:]...)
			return nil
		}
	}
	return entity.ErrNotFound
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

func (r *fakeQRaliasRepo) DeletePage(_ context.Context, pageID string, userID string) error {
	page, ok := r.pages[pageID]
	if !ok || page.UserID != userID {
		return entity.ErrNotFound
	}
	delete(r.pages, pageID)
	aliases := r.aliases[:0]
	for _, alias := range r.aliases {
		if alias.PageID != pageID {
			aliases = append(aliases, alias)
		}
	}
	r.aliases = aliases
	for receiptID, receipt := range r.receipts {
		if receipt.PageID == pageID {
			delete(r.receipts, receiptID)
		}
	}
	return nil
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
			aliases := []entity.Alias{}
			for _, alias := range r.aliases {
				if alias.PageID == page.ID {
					aliases = append(aliases, alias)
				}
			}
			return &entity.PublicPage{Page: page, Aliases: aliases}, nil
		}
	}
	return nil, entity.ErrNotFound
}

func (r *fakeQRaliasRepo) CreateReceipt(_ context.Context, receipt *entity.Receipt) error {
	copy := *receipt
	copy.PagePublicID = r.pages[receipt.PageID].PublicID
	copy.PageTitle = r.pages[receipt.PageID].Title
	copy.Bucket = "menu-media"
	copy.ObjectKey = "qralias-receipts/" + receipt.UserID + "/" + receipt.UploadID + "/image.webp"
	copy.ContentType = "image/webp"
	copy.SizeBytes = 100
	copy.Width = 100
	copy.Height = 80
	copy.OriginalName = "receipt.jpg"
	r.receipts[receipt.ID] = copy
	return nil
}

func (r *fakeQRaliasRepo) GetReceipt(_ context.Context, receiptID string) (*entity.Receipt, error) {
	receipt, ok := r.receipts[receiptID]
	if !ok {
		return nil, entity.ErrNotFound
	}
	return &receipt, nil
}

func (r *fakeQRaliasRepo) GetReceiptByUploadID(_ context.Context, uploadID string) (*entity.Receipt, error) {
	for _, receipt := range r.receipts {
		if receipt.UploadID == uploadID {
			return &receipt, nil
		}
	}
	return nil, entity.ErrNotFound
}

func (r *fakeQRaliasRepo) GetReceiptForUser(_ context.Context, receiptID string, userID string) (*entity.Receipt, error) {
	receipt, ok := r.receipts[receiptID]
	if !ok || receipt.UserID != userID {
		return nil, entity.ErrNotFound
	}
	return &receipt, nil
}

func (r *fakeQRaliasRepo) ListReceiptsByUser(_ context.Context, userID string, now time.Time) ([]entity.Receipt, error) {
	receipts := []entity.Receipt{}
	for _, receipt := range r.receipts {
		if receipt.UserID == userID && receipt.DeletedAt == nil && receipt.ExpiresAt.After(now) {
			receipts = append(receipts, receipt)
		}
	}
	return receipts, nil
}

func (r *fakeQRaliasRepo) ListExpiredReceipts(_ context.Context, now time.Time, _ int) ([]entity.Receipt, error) {
	receipts := []entity.Receipt{}
	for _, receipt := range r.receipts {
		if receipt.DeletedAt == nil && !receipt.ExpiresAt.After(now) {
			receipts = append(receipts, receipt)
		}
	}
	return receipts, nil
}

func (r *fakeQRaliasRepo) MarkReceiptDeleted(_ context.Context, receiptID string, userID string, deletedAt time.Time) (*entity.Receipt, error) {
	receipt, ok := r.receipts[receiptID]
	if !ok || receipt.UserID != userID {
		return nil, entity.ErrNotFound
	}
	receipt.DeletedAt = &deletedAt
	r.receipts[receiptID] = receipt
	return &receipt, nil
}

type fakeObjectDeleter struct {
	deletedBucket string
	deletedKey    string
}

func (d *fakeObjectDeleter) DeleteObject(_ context.Context, bucket string, objectKey string) error {
	d.deletedBucket = bucket
	d.deletedKey = objectKey
	return nil
}
