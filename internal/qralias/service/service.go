package service

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sebarray/sebarraytech/internal/qralias/entity"
	"github.com/sebarray/sebarraytech/internal/qralias/repository"
)

type Service interface {
	CreatePage(ctx context.Context, userID string, title string, description string, whatsappPhone string) (*entity.Page, error)
	ListPages(ctx context.Context, userID string) ([]entity.Page, error)
	ListAllPages(ctx context.Context) ([]entity.Page, error)
	GetPageByPublicID(ctx context.Context, publicID string) (*entity.Page, error)
	UpdatePage(ctx context.Context, userID string, pageID string, title string, description string, whatsappPhone string) (*entity.Page, error)
	UpdatePageLogo(ctx context.Context, userID string, pageID string, logoUploadID string) (*entity.Page, error)
	DeletePage(ctx context.Context, userID string, pageID string) error
	AddAlias(ctx context.Context, userID string, pageID string, label string, copyValue string, deepLinkURL string, sortOrder int) (*entity.Alias, error)
	ListAliases(ctx context.Context, userID string, pageID string) ([]entity.Alias, error)
	UpdateAlias(ctx context.Context, userID string, pageID string, aliasID string, label string, copyValue string, deepLinkURL string, sortOrder int) (*entity.Alias, error)
	DeleteAlias(ctx context.Context, userID string, pageID string, aliasID string) error
	GetPublicPage(ctx context.Context, publicID string) (*entity.PublicPage, error)
	CreateReceipt(ctx context.Context, userID string, pageID string, uploadID string) (*entity.Receipt, error)
	ListReceipts(ctx context.Context, userID string) ([]entity.Receipt, error)
	GetActiveReceipt(ctx context.Context, receiptID string) (*entity.Receipt, error)
	DeleteReceipt(ctx context.Context, userID string, receiptID string) (*entity.Receipt, error)
	CleanupExpiredReceipts(ctx context.Context, limit int) (int, error)
}

type ObjectDeleter interface {
	DeleteObject(ctx context.Context, bucket string, objectKey string) error
}

type QRaliasService struct {
	repo        repository.Repository
	objects     ObjectDeleter
	now         func() time.Time
	newID       func() string
	newPublicID func() (string, error)
}

const (
	receiptTTL               = 5 * time.Hour
	defaultReceiptCleanLimit = 100
)

func New(repo repository.Repository, objectDeleters ...ObjectDeleter) *QRaliasService {
	svc := &QRaliasService{
		repo:        repo,
		now:         time.Now,
		newID:       uuid.NewString,
		newPublicID: newPublicID,
	}
	if len(objectDeleters) > 0 {
		svc.objects = objectDeleters[0]
	}
	return svc
}

func (s *QRaliasService) CreatePage(ctx context.Context, userID string, title string, description string, whatsappPhone string) (*entity.Page, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	whatsappPhone = strings.TrimSpace(whatsappPhone)
	if strings.TrimSpace(userID) == "" || title == "" || !validOptionalPhone(whatsappPhone) {
		return nil, entity.ErrInvalidInput
	}

	publicID, err := s.newPublicID()
	if err != nil {
		return nil, err
	}

	now := s.now()
	page := &entity.Page{
		ID:            s.newID(),
		UserID:        userID,
		PublicID:      publicID,
		Title:         title,
		Description:   description,
		WhatsappPhone: whatsappPhone,
		Active:        true,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.CreatePage(ctx, page); err != nil {
		return nil, err
	}
	return page, nil
}

func (s *QRaliasService) ListPages(ctx context.Context, userID string) ([]entity.Page, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, entity.ErrInvalidInput
	}
	return s.repo.ListPagesByUser(ctx, userID)
}

func (s *QRaliasService) ListAllPages(ctx context.Context) ([]entity.Page, error) {
	return s.repo.ListAllPages(ctx)
}

func (s *QRaliasService) GetPageByPublicID(ctx context.Context, publicID string) (*entity.Page, error) {
	publicID = strings.TrimSpace(publicID)
	if publicID == "" {
		return nil, entity.ErrNotFound
	}
	return s.repo.GetPageByPublicID(ctx, publicID)
}

func (s *QRaliasService) UpdatePage(ctx context.Context, userID string, pageID string, title string, description string, whatsappPhone string) (*entity.Page, error) {
	userID = strings.TrimSpace(userID)
	pageID = strings.TrimSpace(pageID)
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	whatsappPhone = strings.TrimSpace(whatsappPhone)
	if userID == "" || pageID == "" || title == "" || !validOptionalPhone(whatsappPhone) {
		return nil, entity.ErrInvalidInput
	}
	return s.repo.UpdatePage(ctx, pageID, userID, title, description, whatsappPhone)
}

func (s *QRaliasService) UpdatePageLogo(ctx context.Context, userID string, pageID string, logoUploadID string) (*entity.Page, error) {
	userID = strings.TrimSpace(userID)
	pageID = strings.TrimSpace(pageID)
	logoUploadID = strings.TrimSpace(logoUploadID)
	if userID == "" || pageID == "" {
		return nil, entity.ErrInvalidInput
	}
	return s.repo.UpdatePageLogo(ctx, pageID, userID, logoUploadID)
}

func (s *QRaliasService) DeletePage(ctx context.Context, userID string, pageID string) error {
	userID = strings.TrimSpace(userID)
	pageID = strings.TrimSpace(pageID)
	if userID == "" || pageID == "" {
		return entity.ErrInvalidInput
	}
	return s.repo.DeletePage(ctx, pageID, userID)
}

func (s *QRaliasService) AddAlias(ctx context.Context, userID string, pageID string, label string, copyValue string, deepLinkURL string, sortOrder int) (*entity.Alias, error) {
	userID = strings.TrimSpace(userID)
	pageID = strings.TrimSpace(pageID)
	label = strings.TrimSpace(label)
	copyValue = strings.TrimSpace(copyValue)
	deepLinkURL = strings.TrimSpace(deepLinkURL)
	if userID == "" || pageID == "" || label == "" || copyValue == "" {
		return nil, entity.ErrInvalidInput
	}

	if _, err := s.repo.GetPageByIDForUser(ctx, pageID, userID); err != nil {
		return nil, err
	}

	alias := &entity.Alias{
		ID:          s.newID(),
		PageID:      pageID,
		Label:       label,
		CopyValue:   copyValue,
		DeepLinkURL: deepLinkURL,
		SortOrder:   sortOrder,
		CreatedAt:   s.now(),
	}

	if err := s.repo.CreateAlias(ctx, alias); err != nil {
		return nil, err
	}
	return alias, nil
}

func (s *QRaliasService) ListAliases(ctx context.Context, userID string, pageID string) ([]entity.Alias, error) {
	userID = strings.TrimSpace(userID)
	pageID = strings.TrimSpace(pageID)
	if userID == "" || pageID == "" {
		return nil, entity.ErrInvalidInput
	}
	if _, err := s.repo.GetPageByIDForUser(ctx, pageID, userID); err != nil {
		return nil, err
	}
	return s.repo.ListAliasesByPageForUser(ctx, pageID, userID)
}

func (s *QRaliasService) UpdateAlias(ctx context.Context, userID string, pageID string, aliasID string, label string, copyValue string, deepLinkURL string, sortOrder int) (*entity.Alias, error) {
	userID = strings.TrimSpace(userID)
	pageID = strings.TrimSpace(pageID)
	aliasID = strings.TrimSpace(aliasID)
	label = strings.TrimSpace(label)
	copyValue = strings.TrimSpace(copyValue)
	deepLinkURL = strings.TrimSpace(deepLinkURL)
	if userID == "" || pageID == "" || aliasID == "" || label == "" || copyValue == "" {
		return nil, entity.ErrInvalidInput
	}
	return s.repo.UpdateAlias(ctx, pageID, aliasID, userID, label, copyValue, deepLinkURL, sortOrder)
}

func (s *QRaliasService) DeleteAlias(ctx context.Context, userID string, pageID string, aliasID string) error {
	userID = strings.TrimSpace(userID)
	pageID = strings.TrimSpace(pageID)
	aliasID = strings.TrimSpace(aliasID)
	if userID == "" || pageID == "" || aliasID == "" {
		return entity.ErrInvalidInput
	}
	return s.repo.DeleteAlias(ctx, pageID, aliasID, userID)
}

func (s *QRaliasService) GetPublicPage(ctx context.Context, publicID string) (*entity.PublicPage, error) {
	publicID = strings.TrimSpace(publicID)
	if publicID == "" {
		return nil, entity.ErrNotFound
	}
	return s.repo.GetPublicPage(ctx, publicID)
}

func (s *QRaliasService) CreateReceipt(ctx context.Context, userID string, pageID string, uploadID string) (*entity.Receipt, error) {
	userID = strings.TrimSpace(userID)
	pageID = strings.TrimSpace(pageID)
	uploadID = strings.TrimSpace(uploadID)
	if userID == "" || pageID == "" || uploadID == "" {
		return nil, entity.ErrInvalidInput
	}

	if _, err := s.repo.GetPageByIDForUser(ctx, pageID, userID); err != nil {
		return nil, err
	}
	if existing, err := s.repo.GetReceiptByUploadID(ctx, uploadID); err == nil {
		if existing.UserID != userID || existing.PageID != pageID || existing.DeletedAt != nil {
			return nil, entity.ErrInvalidInput
		}
		return existing, nil
	} else if !errors.Is(err, entity.ErrNotFound) {
		return nil, err
	}

	now := s.now()
	receipt := &entity.Receipt{
		ID:        s.newID(),
		PageID:    pageID,
		UserID:    userID,
		UploadID:  uploadID,
		CreatedAt: now,
		ExpiresAt: now.Add(receiptTTL),
	}
	if err := s.repo.CreateReceipt(ctx, receipt); err != nil {
		return nil, err
	}
	return s.repo.GetReceipt(ctx, receipt.ID)
}

func (s *QRaliasService) ListReceipts(ctx context.Context, userID string) ([]entity.Receipt, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, entity.ErrInvalidInput
	}
	_, _ = s.CleanupExpiredReceipts(ctx, defaultReceiptCleanLimit)
	return s.repo.ListReceiptsByUser(ctx, userID, s.now())
}

func (s *QRaliasService) GetActiveReceipt(ctx context.Context, receiptID string) (*entity.Receipt, error) {
	receiptID = strings.TrimSpace(receiptID)
	if receiptID == "" {
		return nil, entity.ErrNotFound
	}

	receipt, err := s.repo.GetReceipt(ctx, receiptID)
	if err != nil {
		return nil, err
	}
	if receipt.DeletedAt != nil {
		return nil, entity.ErrNotFound
	}
	if !receipt.ExpiresAt.After(s.now()) {
		_, _ = s.DeleteReceipt(ctx, receipt.UserID, receipt.ID)
		return nil, entity.ErrNotFound
	}
	return receipt, nil
}

func (s *QRaliasService) DeleteReceipt(ctx context.Context, userID string, receiptID string) (*entity.Receipt, error) {
	userID = strings.TrimSpace(userID)
	receiptID = strings.TrimSpace(receiptID)
	if userID == "" || receiptID == "" {
		return nil, entity.ErrInvalidInput
	}

	receipt, err := s.repo.GetReceiptForUser(ctx, receiptID, userID)
	if err != nil {
		return nil, err
	}
	if receipt.DeletedAt != nil {
		return nil, entity.ErrNotFound
	}

	if err := s.deleteReceiptObject(ctx, receipt); err != nil {
		return nil, err
	}
	return s.repo.MarkReceiptDeleted(ctx, receipt.ID, receipt.UserID, s.now())
}

func (s *QRaliasService) CleanupExpiredReceipts(ctx context.Context, limit int) (int, error) {
	if limit <= 0 {
		limit = defaultReceiptCleanLimit
	}
	receipts, err := s.repo.ListExpiredReceipts(ctx, s.now(), limit)
	if err != nil {
		return 0, err
	}

	deleted := 0
	var firstErr error
	for i := range receipts {
		receipt := receipts[i]
		if err := s.deleteReceiptObject(ctx, &receipt); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if _, err := s.repo.MarkReceiptDeleted(ctx, receipt.ID, receipt.UserID, s.now()); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		deleted++
	}
	return deleted, firstErr
}

func (s *QRaliasService) deleteReceiptObject(ctx context.Context, receipt *entity.Receipt) error {
	if s.objects == nil {
		return nil
	}
	return s.objects.DeleteObject(ctx, receipt.Bucket, receipt.ObjectKey)
}

func newPublicID() (string, error) {
	data := make([]byte, 8)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(data)), nil
}

func validOptionalPhone(phone string) bool {
	if phone == "" {
		return true
	}
	if len(phone) < 6 || len(phone) > 30 {
		return false
	}
	digits := 0
	for _, char := range phone {
		if char >= '0' && char <= '9' {
			digits++
			continue
		}
		switch char {
		case '+', ' ', '-', '(', ')':
			continue
		default:
			return false
		}
	}
	return digits >= 6
}
