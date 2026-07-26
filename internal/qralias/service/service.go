package service

import (
	"context"
	"crypto/rand"
	"encoding/base32"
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
	UpdatePage(ctx context.Context, userID string, pageID string, title string, description string, whatsappPhone string) (*entity.Page, error)
	UpdatePageLogo(ctx context.Context, userID string, pageID string, logoUploadID string) (*entity.Page, error)
	AddAlias(ctx context.Context, userID string, pageID string, label string, copyValue string, deepLinkURL string, sortOrder int) (*entity.Alias, error)
	GetPublicPage(ctx context.Context, publicID string) (*entity.PublicPage, error)
}

type QRaliasService struct {
	repo        repository.Repository
	now         func() time.Time
	newID       func() string
	newPublicID func() (string, error)
}

func New(repo repository.Repository) *QRaliasService {
	return &QRaliasService{
		repo:        repo,
		now:         time.Now,
		newID:       uuid.NewString,
		newPublicID: newPublicID,
	}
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

func (s *QRaliasService) AddAlias(ctx context.Context, userID string, pageID string, label string, copyValue string, deepLinkURL string, sortOrder int) (*entity.Alias, error) {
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

func (s *QRaliasService) GetPublicPage(ctx context.Context, publicID string) (*entity.PublicPage, error) {
	publicID = strings.TrimSpace(publicID)
	if publicID == "" {
		return nil, entity.ErrNotFound
	}
	return s.repo.GetPublicPage(ctx, publicID)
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
