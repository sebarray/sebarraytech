package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sebarray/sebarraytech/internal/menu/entity"
	"github.com/sebarray/sebarraytech/internal/menu/repository"
	"golang.org/x/crypto/bcrypt"
)

const (
	defaultThemePreset = "default"
	defaultAccentColor = "green"
)

type Service interface {
	CreateStore(ctx context.Context, userID string, name string, whatsappPhone string, paymentAlias string) (*entity.Store, error)
	ListStores(ctx context.Context, userID string) ([]entity.Store, error)
	ListAllStores(ctx context.Context) ([]entity.Store, error)
	UpdateStoreSettings(ctx context.Context, userID string, storeID string, paymentAlias string, coverImageID string, themePreset string, accentColor string) (*entity.Store, error)
	CreateCategory(ctx context.Context, userID string, storeID string, name string, sortOrder int) (*entity.Category, error)
	ListCategories(ctx context.Context, userID string, storeID string) ([]entity.Category, error)
	DeleteCategory(ctx context.Context, userID string, categoryID string) error
	AddItem(ctx context.Context, userID string, storeID string, name string, description string, priceCents int, categoryID string, promoLabel string, imageUploadID string, active bool, sortOrder int) (*entity.Item, error)
	ListItems(ctx context.Context, userID string, storeID string) ([]entity.Item, error)
	UpdateItem(ctx context.Context, userID string, itemID string, storeID string, name string, description string, priceCents int, categoryID string, promoLabel string, imageUploadID string, active bool, sortOrder int) (*entity.Item, error)
	DeleteItem(ctx context.Context, userID string, itemID string) error
	DeleteStore(ctx context.Context, userID string, storeID string) error
	CreateEmployee(ctx context.Context, ownerUserID string, username string, password string) (*entity.Employee, error)
	ListEmployees(ctx context.Context, ownerUserID string) ([]entity.Employee, error)
	LoginEmployee(ctx context.Context, username string, password string) (*entity.EmployeeAuthToken, error)
	AuthenticateEmployee(ctx context.Context, token string) (*entity.Actor, error)
	GetPublicMenu(ctx context.Context, publicID string) (*entity.PublicMenu, error)
}

type MenuService struct {
	repo        repository.Repository
	now         func() time.Time
	newID       func() string
	newPublicID func() (string, error)
}

func New(repo repository.Repository) *MenuService {
	return &MenuService{
		repo:        repo,
		now:         time.Now,
		newID:       uuid.NewString,
		newPublicID: newPublicID,
	}
}

func (s *MenuService) CreateStore(ctx context.Context, userID string, name string, whatsappPhone string, paymentAlias string) (*entity.Store, error) {
	name = strings.TrimSpace(name)
	whatsappPhone = strings.TrimSpace(whatsappPhone)
	paymentAlias = strings.TrimSpace(paymentAlias)
	if userID == "" || name == "" || whatsappPhone == "" {
		return nil, entity.ErrInvalidInput
	}

	publicID, err := s.newPublicID()
	if err != nil {
		return nil, err
	}

	now := s.now()
	store := &entity.Store{
		ID:            s.newID(),
		UserID:        userID,
		PublicID:      publicID,
		Name:          name,
		WhatsappPhone: whatsappPhone,
		PaymentAlias:  paymentAlias,
		ThemePreset:   defaultThemePreset,
		AccentColor:   defaultAccentColor,
		Active:        true,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.CreateStore(ctx, store); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *MenuService) ListStores(ctx context.Context, userID string) ([]entity.Store, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, entity.ErrInvalidInput
	}
	return s.repo.ListStoresByUser(ctx, userID)
}

func (s *MenuService) ListAllStores(ctx context.Context) ([]entity.Store, error) {
	return s.repo.ListAllStores(ctx)
}

func (s *MenuService) UpdateStoreSettings(ctx context.Context, userID string, storeID string, paymentAlias string, coverImageID string, themePreset string, accentColor string) (*entity.Store, error) {
	userID = strings.TrimSpace(userID)
	storeID = strings.TrimSpace(storeID)
	paymentAlias = strings.TrimSpace(paymentAlias)
	coverImageID = strings.TrimSpace(coverImageID)
	themePreset = normalizeThemePreset(themePreset)
	accentColor = normalizeAccentColor(accentColor)
	if userID == "" || storeID == "" {
		return nil, entity.ErrInvalidInput
	}

	store, err := s.repo.GetStoreByIDForUser(ctx, storeID, userID)
	if err != nil {
		return nil, err
	}

	store.PaymentAlias = paymentAlias
	store.CoverImageID = coverImageID
	store.ThemePreset = themePreset
	store.AccentColor = accentColor
	store.UpdatedAt = s.now()

	if err := s.repo.UpdateStoreSettings(ctx, store, userID); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *MenuService) CreateCategory(ctx context.Context, userID string, storeID string, name string, sortOrder int) (*entity.Category, error) {
	userID = strings.TrimSpace(userID)
	storeID = strings.TrimSpace(storeID)
	name = strings.TrimSpace(name)
	if userID == "" || storeID == "" || name == "" {
		return nil, entity.ErrInvalidInput
	}
	if len(name) > 60 {
		return nil, entity.ErrInvalidInput
	}
	if _, err := s.repo.GetStoreByIDForUser(ctx, storeID, userID); err != nil {
		return nil, err
	}
	existingCategories, err := s.repo.ListCategoriesByStoreForUser(ctx, storeID, userID)
	if err != nil {
		return nil, err
	}
	for _, category := range existingCategories {
		if strings.EqualFold(strings.TrimSpace(category.Name), name) {
			return &category, nil
		}
	}

	category := &entity.Category{
		ID:        s.newID(),
		StoreID:   storeID,
		Name:      name,
		SortOrder: sortOrder,
		CreatedAt: s.now(),
	}
	if err := s.repo.CreateCategory(ctx, category); err != nil {
		return nil, err
	}
	return category, nil
}

func (s *MenuService) ListCategories(ctx context.Context, userID string, storeID string) ([]entity.Category, error) {
	userID = strings.TrimSpace(userID)
	storeID = strings.TrimSpace(storeID)
	if userID == "" || storeID == "" {
		return nil, entity.ErrInvalidInput
	}
	if _, err := s.repo.GetStoreByIDForUser(ctx, storeID, userID); err != nil {
		return nil, err
	}
	return s.repo.ListCategoriesByStoreForUser(ctx, storeID, userID)
}

func (s *MenuService) DeleteCategory(ctx context.Context, userID string, categoryID string) error {
	userID = strings.TrimSpace(userID)
	categoryID = strings.TrimSpace(categoryID)
	if userID == "" || categoryID == "" {
		return entity.ErrInvalidInput
	}
	return s.repo.DeleteCategory(ctx, categoryID, userID)
}

func (s *MenuService) AddItem(ctx context.Context, userID string, storeID string, name string, description string, priceCents int, categoryID string, promoLabel string, imageUploadID string, active bool, sortOrder int) (*entity.Item, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	categoryID = strings.TrimSpace(categoryID)
	promoLabel = strings.TrimSpace(promoLabel)
	imageUploadID = strings.TrimSpace(imageUploadID)
	if userID == "" || storeID == "" || name == "" || categoryID == "" || priceCents < 0 {
		return nil, entity.ErrInvalidInput
	}
	if len(promoLabel) > 40 {
		return nil, entity.ErrInvalidInput
	}

	if _, err := s.repo.GetStoreByIDForUser(ctx, storeID, userID); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetCategoryByIDForStoreForUser(ctx, categoryID, storeID, userID); err != nil {
		return nil, err
	}

	now := s.now()
	item := &entity.Item{
		ID:            s.newID(),
		StoreID:       storeID,
		CategoryID:    categoryID,
		Name:          name,
		Description:   description,
		PriceCents:    priceCents,
		PromoLabel:    promoLabel,
		ImageUploadID: imageUploadID,
		Active:        active,
		SortOrder:     sortOrder,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.CreateItem(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *MenuService) ListItems(ctx context.Context, userID string, storeID string) ([]entity.Item, error) {
	userID = strings.TrimSpace(userID)
	storeID = strings.TrimSpace(storeID)
	if userID == "" || storeID == "" {
		return nil, entity.ErrInvalidInput
	}
	if _, err := s.repo.GetStoreByIDForUser(ctx, storeID, userID); err != nil {
		return nil, err
	}
	return s.repo.ListItemsByStoreForUser(ctx, storeID, userID)
}

func (s *MenuService) UpdateItem(ctx context.Context, userID string, itemID string, storeID string, name string, description string, priceCents int, categoryID string, promoLabel string, imageUploadID string, active bool, sortOrder int) (*entity.Item, error) {
	userID = strings.TrimSpace(userID)
	itemID = strings.TrimSpace(itemID)
	storeID = strings.TrimSpace(storeID)
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	categoryID = strings.TrimSpace(categoryID)
	promoLabel = strings.TrimSpace(promoLabel)
	imageUploadID = strings.TrimSpace(imageUploadID)
	if userID == "" || itemID == "" || storeID == "" || name == "" || categoryID == "" || priceCents < 0 {
		return nil, entity.ErrInvalidInput
	}
	if len(promoLabel) > 40 {
		return nil, entity.ErrInvalidInput
	}

	if _, err := s.repo.GetStoreByIDForUser(ctx, storeID, userID); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetCategoryByIDForStoreForUser(ctx, categoryID, storeID, userID); err != nil {
		return nil, err
	}

	now := s.now()
	item := &entity.Item{
		ID:            itemID,
		StoreID:       storeID,
		CategoryID:    categoryID,
		Name:          name,
		Description:   description,
		PriceCents:    priceCents,
		PromoLabel:    promoLabel,
		ImageUploadID: imageUploadID,
		Active:        active,
		SortOrder:     sortOrder,
		UpdatedAt:     now,
	}

	if err := s.repo.UpdateItem(ctx, item, userID); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *MenuService) DeleteItem(ctx context.Context, userID string, itemID string) error {
	userID = strings.TrimSpace(userID)
	itemID = strings.TrimSpace(itemID)
	if userID == "" || itemID == "" {
		return entity.ErrInvalidInput
	}
	return s.repo.DeleteItem(ctx, itemID, userID)
}

func (s *MenuService) DeleteStore(ctx context.Context, userID string, storeID string) error {
	userID = strings.TrimSpace(userID)
	storeID = strings.TrimSpace(storeID)
	if userID == "" || storeID == "" {
		return entity.ErrInvalidInput
	}
	return s.repo.DeleteStore(ctx, storeID, userID)
}

func (s *MenuService) CreateEmployee(ctx context.Context, ownerUserID string, username string, password string) (*entity.Employee, error) {
	ownerUserID = strings.TrimSpace(ownerUserID)
	username = normalizeUsername(username)
	if ownerUserID == "" {
		return nil, entity.ErrInvalidInput
	}
	if err := validateEmployeeCredentials(username, password); err != nil {
		return nil, err
	}

	if _, err := s.repo.GetEmployeeByUsername(ctx, username); err == nil {
		return nil, entity.ErrUsernameInUse
	} else if !errors.Is(err, entity.ErrNotFound) {
		return nil, err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := s.now()
	employee := &entity.Employee{
		ID:           s.newID(),
		OwnerUserID:  ownerUserID,
		Username:     username,
		PasswordHash: string(passwordHash),
		Active:       true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateEmployee(ctx, employee); err != nil {
		return nil, err
	}
	return employee, nil
}

func (s *MenuService) ListEmployees(ctx context.Context, ownerUserID string) ([]entity.Employee, error) {
	ownerUserID = strings.TrimSpace(ownerUserID)
	if ownerUserID == "" {
		return nil, entity.ErrInvalidInput
	}
	return s.repo.ListEmployeesByOwner(ctx, ownerUserID)
}

func (s *MenuService) LoginEmployee(ctx context.Context, username string, password string) (*entity.EmployeeAuthToken, error) {
	username = normalizeUsername(username)
	if err := validateEmployeeCredentials(username, password); err != nil {
		return nil, err
	}

	employee, err := s.repo.GetEmployeeByUsername(ctx, username)
	if errors.Is(err, entity.ErrNotFound) {
		return nil, entity.ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(employee.PasswordHash), []byte(password)); err != nil {
		return nil, entity.ErrInvalidCredentials
	}

	return s.issueEmployeeToken(ctx, employee)
}

func (s *MenuService) AuthenticateEmployee(ctx context.Context, token string) (*entity.Actor, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, entity.ErrUnauthorized
	}

	employee, err := s.repo.GetEmployeeByTokenHash(ctx, hashToken(token))
	if err != nil {
		return nil, err
	}

	return &entity.Actor{
		Kind:        entity.ActorEmployee,
		ID:          employee.ID,
		OwnerUserID: employee.OwnerUserID,
		Username:    employee.Username,
		Permissions: employeeItemPermissions(),
	}, nil
}

func (s *MenuService) GetPublicMenu(ctx context.Context, publicID string) (*entity.PublicMenu, error) {
	publicID = strings.TrimSpace(publicID)
	if publicID == "" {
		return nil, entity.ErrNotFound
	}
	return s.repo.GetPublicMenu(ctx, publicID)
}

func newPublicID() (string, error) {
	data := make([]byte, 8)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(data)), nil
}

func (s *MenuService) issueEmployeeToken(ctx context.Context, employee *entity.Employee) (*entity.EmployeeAuthToken, error) {
	rawToken, err := newSecret()
	if err != nil {
		return nil, err
	}

	now := s.now()
	expiresAt := now.Add(30 * 24 * time.Hour)
	session := &entity.EmployeeSession{
		ID:         s.newID(),
		EmployeeID: employee.ID,
		TokenHash:  hashToken(rawToken),
		ExpiresAt:  expiresAt,
		CreatedAt:  now,
	}

	if err := s.repo.CreateEmployeeSession(ctx, session); err != nil {
		return nil, err
	}

	return &entity.EmployeeAuthToken{
		Token:     rawToken,
		ExpiresAt: expiresAt,
		Employee:  *employee,
	}, nil
}

func validateEmployeeCredentials(username string, password string) error {
	if len(username) < 3 || len(username) > 40 || strings.ContainsAny(username, " \t\r\n") {
		return entity.ErrInvalidInput
	}
	if len(password) < 8 {
		return entity.ErrInvalidInput
	}
	return nil
}

func normalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

func employeeItemPermissions() []string {
	return []string{"items:create", "items:update", "items:delete"}
}

func normalizeThemePreset(value string) string {
	switch strings.TrimSpace(value) {
	case "compact", "editorial":
		return strings.TrimSpace(value)
	default:
		return defaultThemePreset
	}
}

func normalizeAccentColor(value string) string {
	switch strings.TrimSpace(value) {
	case "gold", "blue", "red":
		return strings.TrimSpace(value)
	default:
		return defaultAccentColor
	}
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
