package http

import (
	"context"
	"errors"
	"io"
	"log/slog"
	nethttp "net/http"
	"net/url"
	"strconv"
	"strings"

	iamentity "github.com/sebarray/sebarraytech/internal/iam/entity"
	mediaentity "github.com/sebarray/sebarraytech/internal/media/entity"
	mediaservice "github.com/sebarray/sebarraytech/internal/media/service"
	"github.com/sebarray/sebarraytech/internal/menu/entity"
	"github.com/sebarray/sebarraytech/internal/platform/httpx"
)

type MenuService interface {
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

type MediaService interface {
	CreateImageUpload(ctx context.Context, userID string, req mediaservice.ImageUploadRequest) (*mediaentity.PresignedUpload, error)
	UploadImageObject(ctx context.Context, userID string, uploadID string, reader io.Reader, sizeBytes int64) (*mediaentity.Upload, error)
	CompleteImageUpload(ctx context.Context, userID string, uploadID string) (*mediaentity.Upload, error)
	VerifyCompletedUpload(ctx context.Context, userID string, uploadID string) error
	OpenCompletedImage(ctx context.Context, uploadID string) (*mediaentity.Upload, io.ReadCloser, error)
}

type AuthService interface {
	Authenticate(ctx context.Context, product iamentity.Product, token string) (*iamentity.AuthenticatedUser, error)
}

type Renderer interface {
	Render(w nethttp.ResponseWriter, name string, data any)
}

type Handler struct {
	service  MenuService
	media    MediaService
	auth     AuthService
	renderer Renderer
	logger   *slog.Logger
}

func NewHandler(service MenuService, media MediaService, auth AuthService, renderer Renderer, logger *slog.Logger) *Handler {
	return &Handler{service: service, media: media, auth: auth, renderer: renderer, logger: logger}
}

func (h *Handler) RegisterRoutes(mux *nethttp.ServeMux) {
	mux.HandleFunc("GET /menu", h.landing)
	mux.HandleFunc("GET /menu/login", h.loginPage)
	mux.HandleFunc("GET /menu/employee/login", h.employeeLoginPage)
	mux.HandleFunc("GET /menu/user", h.userPage)
	mux.HandleFunc("GET /menu/media/images/{uploadID}", h.serveImage)
	mux.HandleFunc("GET /menu/{publicID}", h.publicMenu)
	mux.HandleFunc("GET /menu/api/me", h.me)
	mux.HandleFunc("POST /menu/api/employee/login", h.employeeLogin)
	mux.HandleFunc("GET /menu/api/employee/me", h.me)
	mux.HandleFunc("POST /menu/api/user/stores", h.createStore)
	mux.HandleFunc("GET /menu/api/user/stores", h.listStores)
	mux.HandleFunc("PUT /menu/api/user/stores/{storeID}/settings", h.updateStoreSettings)
	mux.HandleFunc("DELETE /menu/api/user/stores/{storeID}", h.deleteStore)
	mux.HandleFunc("POST /menu/api/user/categories", h.createCategory)
	mux.HandleFunc("GET /menu/api/user/categories", h.listCategories)
	mux.HandleFunc("DELETE /menu/api/user/categories/{categoryID}", h.deleteCategory)
	mux.HandleFunc("POST /menu/api/user/items", h.addItem)
	mux.HandleFunc("GET /menu/api/user/items", h.listItems)
	mux.HandleFunc("PUT /menu/api/user/items/{itemID}", h.updateItem)
	mux.HandleFunc("DELETE /menu/api/user/items/{itemID}", h.deleteItem)
	mux.HandleFunc("POST /menu/api/user/uploads/images", h.createImageUpload)
	mux.HandleFunc("PUT /menu/api/user/uploads/images/{uploadID}/object", h.uploadImageObject)
	mux.HandleFunc("POST /menu/api/user/uploads/images/{uploadID}/complete", h.completeImageUpload)
	mux.HandleFunc("POST /menu/api/user/employees", h.createEmployee)
	mux.HandleFunc("GET /menu/api/user/employees", h.listEmployees)
	mux.HandleFunc("POST /menu/api/user/stores/{storeID}/items", h.addItem)
	mux.HandleFunc("GET /menu/api/admin/stores", h.adminListStores)
}

func (h *Handler) landing(w nethttp.ResponseWriter, r *nethttp.Request) {
	h.renderer.Render(w, "app.html", appPage("menu-landing", "Menu", nil))
}

func (h *Handler) loginPage(w nethttp.ResponseWriter, r *nethttp.Request) {
	h.renderer.Render(w, "app.html", appPage("auth", "Ingresar a Menu", authLoginPage{
		Product:          "menu",
		ProductName:      "Menu",
		Title:            "Ingresar a Menu",
		Description:      "Administra tu carta, productos y pedidos generados para WhatsApp desde un espacio privado.",
		LoginEndpoint:    "/menu/api/auth/login",
		RegisterEndpoint: "/menu/api/auth/register",
		StorageKey:       "menu:token",
		HomePath:         "/menu/user",
		LandingPath:      "/menu",
	}))
}

func (h *Handler) employeeLoginPage(w nethttp.ResponseWriter, r *nethttp.Request) {
	h.renderer.Render(w, "app.html", appPage("menu-employee-login", "Menu - Empleados", nil))
}

func (h *Handler) userPage(w nethttp.ResponseWriter, r *nethttp.Request) {
	h.renderer.Render(w, "app.html", appPage("menu-dashboard", "Menu - Panel", nil))
}

func (h *Handler) publicMenu(w nethttp.ResponseWriter, r *nethttp.Request) {
	menu, err := h.service.GetPublicMenu(r.Context(), r.PathValue("publicID"))
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			nethttp.NotFound(w, r)
			return
		}
		h.logger.Error("menu public page error", "error", err)
		httpx.WriteError(w, nethttp.StatusInternalServerError, "internal_error")
		return
	}

	publicMenu := withPublicMenuImageURLs(menu)
	h.renderer.Render(w, "app.html", appPage("menu-public", publicMenu.Store.Name+" - Menu", publicMenu))
}

type createStoreRequest struct {
	Name          string `json:"name"`
	WhatsappPhone string `json:"whatsapp_phone"`
	PaymentAlias  string `json:"payment_alias"`
}

func (h *Handler) createStore(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.ownerFromRequest(w, r)
	if !ok {
		return
	}

	var req createStoreRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
		return
	}

	store, err := h.service.CreateStore(r.Context(), user.ID, req.Name, req.WhatsappPhone, req.PaymentAlias)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusCreated, store)
}

func (h *Handler) listStores(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor, ok := h.actorFromRequest(w, r)
	if !ok {
		return
	}

	stores, err := h.service.ListStores(r.Context(), actor.OwnerUserID)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, map[string]any{"stores": withStoreImageURLs(stores)})
}

type updateStoreSettingsRequest struct {
	PaymentAlias       string `json:"payment_alias"`
	CoverImageUploadID string `json:"cover_image_upload_id"`
	ThemePreset        string `json:"theme_preset"`
	AccentColor        string `json:"accent_color"`
}

func (h *Handler) updateStoreSettings(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.ownerFromRequest(w, r)
	if !ok {
		return
	}

	var req updateStoreSettingsRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
		return
	}
	if err := h.media.VerifyCompletedUpload(r.Context(), user.ID, req.CoverImageUploadID); err != nil {
		h.writeMediaError(w, err)
		return
	}

	store, err := h.service.UpdateStoreSettings(r.Context(), user.ID, r.PathValue("storeID"), req.PaymentAlias, req.CoverImageUploadID, req.ThemePreset, req.AccentColor)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, withStoreImageURL(store))
}

func (h *Handler) deleteStore(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.ownerFromRequest(w, r)
	if !ok {
		return
	}

	if err := h.service.DeleteStore(r.Context(), user.ID, r.PathValue("storeID")); err != nil {
		h.writeError(w, err)
		return
	}

	w.WriteHeader(nethttp.StatusNoContent)
}

type createCategoryRequest struct {
	StoreID   string `json:"store_id"`
	Name      string `json:"name"`
	SortOrder int    `json:"sort_order"`
}

func (h *Handler) createCategory(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.ownerFromRequest(w, r)
	if !ok {
		return
	}

	var req createCategoryRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
		return
	}

	category, err := h.service.CreateCategory(r.Context(), user.ID, req.StoreID, req.Name, req.SortOrder)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusCreated, category)
}

func (h *Handler) listCategories(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor, ok := h.actorFromRequest(w, r)
	if !ok {
		return
	}

	categories, err := h.service.ListCategories(r.Context(), actor.OwnerUserID, r.URL.Query().Get("store_id"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, map[string]any{"categories": categories})
}

func (h *Handler) deleteCategory(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.ownerFromRequest(w, r)
	if !ok {
		return
	}

	if err := h.service.DeleteCategory(r.Context(), user.ID, r.PathValue("categoryID")); err != nil {
		h.writeError(w, err)
		return
	}

	w.WriteHeader(nethttp.StatusNoContent)
}

type addItemRequest struct {
	StoreID       string `json:"store_id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	PriceCents    int    `json:"price_cents"`
	CategoryID    string `json:"category_id"`
	PromoLabel    string `json:"promo_label"`
	ImageUploadID string `json:"image_upload_id"`
	Active        *bool  `json:"active"`
	SortOrder     int    `json:"sort_order"`
}

func (h *Handler) addItem(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor, ok := h.actorFromRequest(w, r)
	if !ok {
		return
	}

	var req addItemRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
		return
	}

	storeID := req.StoreID
	if storeID == "" {
		storeID = r.PathValue("storeID")
	}
	if err := h.media.VerifyCompletedUpload(r.Context(), actor.OwnerUserID, req.ImageUploadID); err != nil {
		h.writeMediaError(w, err)
		return
	}

	active := true
	if req.Active != nil {
		active = *req.Active
	}

	item, err := h.service.AddItem(r.Context(), actor.OwnerUserID, storeID, req.Name, req.Description, req.PriceCents, req.CategoryID, req.PromoLabel, req.ImageUploadID, active, req.SortOrder)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusCreated, item)
}

func (h *Handler) listItems(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor, ok := h.actorFromRequest(w, r)
	if !ok {
		return
	}

	items, err := h.service.ListItems(r.Context(), actor.OwnerUserID, r.URL.Query().Get("store_id"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, map[string]any{"items": withItemImageURLs(items)})
}

func (h *Handler) serveImage(w nethttp.ResponseWriter, r *nethttp.Request) {
	upload, reader, err := h.media.OpenCompletedImage(r.Context(), r.PathValue("uploadID"))
	if err != nil {
		switch {
		case mediaservice.IsObjectStoreUnavailable(err):
			httpx.WriteError(w, nethttp.StatusServiceUnavailable, "object_store_unavailable")
		case errors.Is(err, mediaentity.ErrNotFound), mediaservice.IsInvalidUploadError(err):
			nethttp.NotFound(w, r)
		default:
			h.logger.Error("media image error", "error", err)
			httpx.WriteError(w, nethttp.StatusInternalServerError, "internal_error")
		}
		return
	}
	defer reader.Close()

	w.Header().Set("Content-Type", upload.ContentType)
	w.Header().Set("Content-Length", strconv.FormatInt(upload.SizeBytes, 10))
	w.Header().Set("Cache-Control", "public, max-age=3600")
	if _, err := io.Copy(w, reader); err != nil {
		h.logger.Error("media image stream error", "error", err)
	}
}

type updateItemRequest struct {
	StoreID       string `json:"store_id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	PriceCents    int    `json:"price_cents"`
	CategoryID    string `json:"category_id"`
	PromoLabel    string `json:"promo_label"`
	ImageUploadID string `json:"image_upload_id"`
	Active        bool   `json:"active"`
	SortOrder     int    `json:"sort_order"`
}

func (h *Handler) updateItem(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor, ok := h.actorFromRequest(w, r)
	if !ok {
		return
	}

	var req updateItemRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
		return
	}
	if err := h.media.VerifyCompletedUpload(r.Context(), actor.OwnerUserID, req.ImageUploadID); err != nil {
		h.writeMediaError(w, err)
		return
	}

	item, err := h.service.UpdateItem(r.Context(), actor.OwnerUserID, r.PathValue("itemID"), req.StoreID, req.Name, req.Description, req.PriceCents, req.CategoryID, req.PromoLabel, req.ImageUploadID, req.Active, req.SortOrder)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, item)
}

func (h *Handler) deleteItem(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor, ok := h.actorFromRequest(w, r)
	if !ok {
		return
	}

	if err := h.service.DeleteItem(r.Context(), actor.OwnerUserID, r.PathValue("itemID")); err != nil {
		h.writeError(w, err)
		return
	}

	w.WriteHeader(nethttp.StatusNoContent)
}

func (h *Handler) createImageUpload(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor, ok := h.actorFromRequest(w, r)
	if !ok {
		return
	}

	var req mediaservice.ImageUploadRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
		return
	}

	upload, err := h.media.CreateImageUpload(r.Context(), actor.OwnerUserID, req)
	if err != nil {
		h.writeMediaError(w, err)
		return
	}
	upload.UploadURL = menuUploadObjectURL(upload.Upload.ID)

	httpx.WriteJSON(w, nethttp.StatusCreated, upload)
}

func (h *Handler) completeImageUpload(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor, ok := h.actorFromRequest(w, r)
	if !ok {
		return
	}

	upload, err := h.media.CompleteImageUpload(r.Context(), actor.OwnerUserID, r.PathValue("uploadID"))
	if err != nil {
		h.writeMediaError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, upload)
}

func (h *Handler) uploadImageObject(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor, ok := h.actorFromRequest(w, r)
	if !ok {
		return
	}

	upload, err := h.media.UploadImageObject(r.Context(), actor.OwnerUserID, r.PathValue("uploadID"), r.Body, r.ContentLength)
	if err != nil {
		h.writeMediaError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, upload)
}

type employeeCredentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *Handler) createEmployee(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.ownerFromRequest(w, r)
	if !ok {
		return
	}

	var req employeeCredentialsRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
		return
	}

	employee, err := h.service.CreateEmployee(r.Context(), user.ID, req.Username, req.Password)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusCreated, employee)
}

func (h *Handler) listEmployees(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.ownerFromRequest(w, r)
	if !ok {
		return
	}

	employees, err := h.service.ListEmployees(r.Context(), user.ID)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, map[string]any{"employees": employees})
}

func (h *Handler) employeeLogin(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req employeeCredentialsRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
		return
	}

	token, err := h.service.LoginEmployee(r.Context(), req.Username, req.Password)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, token)
}

func (h *Handler) me(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor, ok := h.actorFromRequest(w, r)
	if !ok {
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, actor)
}

func (h *Handler) adminListStores(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.ownerFromRequest(w, r)
	if !ok {
		return
	}
	if !user.Role.IsAdmin() {
		httpx.WriteError(w, nethttp.StatusForbidden, "forbidden")
		return
	}

	stores, err := h.service.ListAllStores(r.Context())
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, map[string]any{"stores": stores})
}

func (h *Handler) ownerFromRequest(w nethttp.ResponseWriter, r *nethttp.Request) (*iamentity.AuthenticatedUser, bool) {
	user, err := h.auth.Authenticate(r.Context(), iamentity.ProductMenu, httpx.BearerToken(r))
	if err != nil {
		httpx.WriteError(w, nethttp.StatusUnauthorized, "unauthorized")
		return nil, false
	}
	return user, true
}

func (h *Handler) actorFromRequest(w nethttp.ResponseWriter, r *nethttp.Request) (*entity.Actor, bool) {
	token := httpx.BearerToken(r)
	if token == "" {
		httpx.WriteError(w, nethttp.StatusUnauthorized, "unauthorized")
		return nil, false
	}

	user, err := h.auth.Authenticate(r.Context(), iamentity.ProductMenu, token)
	if err == nil {
		return &entity.Actor{
			Kind:        entity.ActorOwner,
			ID:          user.ID,
			OwnerUserID: user.ID,
			Email:       user.Email,
			Permissions: []string{"stores:create", "stores:update", "stores:delete", "categories:create", "categories:delete", "employees:create", "items:create", "items:update", "items:delete"},
		}, true
	}

	employee, err := h.service.AuthenticateEmployee(r.Context(), token)
	if err != nil {
		httpx.WriteError(w, nethttp.StatusUnauthorized, "unauthorized")
		return nil, false
	}

	return employee, true
}

func (h *Handler) writeError(w nethttp.ResponseWriter, err error) {
	switch {
	case errors.Is(err, entity.ErrInvalidInput):
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_input")
	case errors.Is(err, entity.ErrInvalidCredentials):
		httpx.WriteError(w, nethttp.StatusUnauthorized, "invalid_credentials")
	case errors.Is(err, entity.ErrUnauthorized):
		httpx.WriteError(w, nethttp.StatusUnauthorized, "unauthorized")
	case errors.Is(err, entity.ErrUsernameInUse):
		httpx.WriteError(w, nethttp.StatusConflict, "username_in_use")
	case errors.Is(err, entity.ErrNotFound):
		httpx.WriteError(w, nethttp.StatusNotFound, "not_found")
	case errors.Is(err, entity.ErrForbidden):
		httpx.WriteError(w, nethttp.StatusForbidden, "forbidden")
	default:
		h.logger.Error("menu handler error", "error", err)
		httpx.WriteError(w, nethttp.StatusInternalServerError, "internal_error")
	}
}

func (h *Handler) writeMediaError(w nethttp.ResponseWriter, err error) {
	switch {
	case mediaservice.IsInvalidUploadError(err), errors.Is(err, mediaentity.ErrInvalidInput):
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_upload")
	case mediaservice.IsObjectStoreUnavailable(err):
		httpx.WriteError(w, nethttp.StatusServiceUnavailable, "object_store_unavailable")
	case errors.Is(err, mediaentity.ErrNotFound):
		httpx.WriteError(w, nethttp.StatusNotFound, "upload_not_found")
	case errors.Is(err, mediaentity.ErrUnauthorized):
		httpx.WriteError(w, nethttp.StatusUnauthorized, "unauthorized")
	default:
		h.logger.Error("media handler error", "error", err)
		httpx.WriteError(w, nethttp.StatusInternalServerError, "internal_error")
	}
}

func withPublicMenuImageURLs(menu *entity.PublicMenu) *entity.PublicMenu {
	if menu == nil {
		return nil
	}
	menu.Store = withStoreImageURL(&menu.Store)
	menu.Items = withItemImageURLs(menu.Items)
	menu.CategorySections = buildCategorySections(menu.Categories, menu.Items)
	return menu
}

func withStoreImageURLs(stores []entity.Store) []entity.Store {
	for i := range stores {
		stores[i] = withStoreImageURL(&stores[i])
	}
	return stores
}

func withStoreImageURL(store *entity.Store) entity.Store {
	if store == nil {
		return entity.Store{}
	}
	store.CoverImageURL = menuImageURL(store.CoverImageID)
	return *store
}

func withItemImageURLs(items []entity.Item) []entity.Item {
	for i := range items {
		items[i].ImageURL = menuImageURL(items[i].ImageUploadID)
	}
	return items
}

func buildCategorySections(categories []entity.Category, items []entity.Item) []entity.CategorySection {
	sections := []entity.CategorySection{}
	byID := map[string]int{}

	for _, category := range categories {
		byID[category.ID] = len(sections)
		sections = append(sections, entity.CategorySection{Category: category})
	}

	uncategorized := entity.CategorySection{
		Category: entity.Category{Name: "Otros"},
	}

	for _, item := range items {
		if item.CategoryID == "" {
			uncategorized.Items = append(uncategorized.Items, item)
			continue
		}
		index, ok := byID[item.CategoryID]
		if !ok {
			uncategorized.Items = append(uncategorized.Items, item)
			continue
		}
		sections[index].Items = append(sections[index].Items, item)
	}

	result := []entity.CategorySection{}
	for _, section := range sections {
		if len(section.Items) > 0 {
			result = append(result, section)
		}
	}
	if len(uncategorized.Items) > 0 {
		result = append(result, uncategorized)
	}
	return result
}

func menuImageURL(uploadID string) string {
	uploadID = strings.TrimSpace(uploadID)
	if uploadID == "" {
		return ""
	}
	return "/menu/media/images/" + url.PathEscape(uploadID)
}

func menuUploadObjectURL(uploadID string) string {
	return "/menu/api/user/uploads/images/" + url.PathEscape(strings.TrimSpace(uploadID)) + "/object"
}

type authLoginPage struct {
	Product          string
	ProductName      string
	Title            string
	Description      string
	LoginEndpoint    string
	RegisterEndpoint string
	StorageKey       string
	HomePath         string
	LandingPath      string
}

func appPage(page string, title string, props any) map[string]any {
	if props == nil {
		props = map[string]any{}
	}
	return map[string]any{
		"Page":  page,
		"Title": title,
		"Props": props,
	}
}
