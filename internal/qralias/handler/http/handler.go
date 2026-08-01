package http

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	nethttp "net/http"
	"net/url"
	"strings"

	iamentity "github.com/sebarray/sebarraytech/internal/iam/entity"
	mediaentity "github.com/sebarray/sebarraytech/internal/media/entity"
	mediaservice "github.com/sebarray/sebarraytech/internal/media/service"
	"github.com/sebarray/sebarraytech/internal/platform/httpx"
	"github.com/sebarray/sebarraytech/internal/qralias/entity"
)

type QRaliasService interface {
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
	service  QRaliasService
	media    MediaService
	auth     AuthService
	renderer Renderer
	logger   *slog.Logger
}

func NewHandler(service QRaliasService, media MediaService, auth AuthService, renderer Renderer, logger *slog.Logger) *Handler {
	return &Handler{service: service, media: media, auth: auth, renderer: renderer, logger: logger}
}

func (h *Handler) RegisterRoutes(mux *nethttp.ServeMux) {
	mux.HandleFunc("GET /qralias", h.landing)
	mux.HandleFunc("GET /qralias/login", h.loginPage)
	mux.HandleFunc("GET /qralias/user", h.userPage)
	mux.HandleFunc("GET /qralias/media/images/{uploadID}", h.serveImage)
	mux.HandleFunc("GET /qralias/comprobantes/{receiptID}", h.receiptPage)
	mux.HandleFunc("GET /qralias/comprobantes/{receiptID}/image", h.serveReceiptImage)
	mux.HandleFunc("GET /qralias/comprobantes/{receiptID}/download", h.downloadReceipt)
	mux.HandleFunc("GET /qralias/{publicID}", h.publicPage)
	mux.HandleFunc("POST /qralias/api/user/pages", h.createPage)
	mux.HandleFunc("GET /qralias/api/user/pages", h.listPages)
	mux.HandleFunc("PUT /qralias/api/user/pages/{pageID}", h.updatePage)
	mux.HandleFunc("PUT /qralias/api/user/pages/{pageID}/logo", h.updatePageLogo)
	mux.HandleFunc("DELETE /qralias/api/user/pages/{pageID}", h.deletePage)
	mux.HandleFunc("GET /qralias/api/user/pages/{pageID}/aliases", h.listAliases)
	mux.HandleFunc("POST /qralias/api/user/pages/{pageID}/aliases", h.addAlias)
	mux.HandleFunc("PUT /qralias/api/user/pages/{pageID}/aliases/{aliasID}", h.updateAlias)
	mux.HandleFunc("DELETE /qralias/api/user/pages/{pageID}/aliases/{aliasID}", h.deleteAlias)
	mux.HandleFunc("POST /qralias/api/user/uploads/images", h.createImageUpload)
	mux.HandleFunc("PUT /qralias/api/user/uploads/images/{uploadID}/object", h.uploadImageObject)
	mux.HandleFunc("POST /qralias/api/user/uploads/images/{uploadID}/complete", h.completeImageUpload)
	mux.HandleFunc("POST /qralias/api/public/pages/{publicID}/receipts/uploads", h.createReceiptUpload)
	mux.HandleFunc("PUT /qralias/api/public/pages/{publicID}/receipts/uploads/{uploadID}/object", h.uploadReceiptObject)
	mux.HandleFunc("POST /qralias/api/public/pages/{publicID}/receipts/uploads/{uploadID}/complete", h.completeReceiptUpload)
	mux.HandleFunc("GET /qralias/api/user/receipts", h.listReceipts)
	mux.HandleFunc("DELETE /qralias/api/user/receipts/{receiptID}", h.deleteReceipt)
	mux.HandleFunc("GET /qralias/api/admin/pages", h.adminListPages)
}

func (h *Handler) landing(w nethttp.ResponseWriter, r *nethttp.Request) {
	h.renderer.Render(w, "app.html", appPage("qralias-landing", "QR Alias", nil))
}

func (h *Handler) loginPage(w nethttp.ResponseWriter, r *nethttp.Request) {
	h.renderer.Render(w, "app.html", appPage("auth", "Ingresar a QR Alias", authLoginPage{
		Product:          "qralias",
		ProductName:      "QR Alias",
		Title:            "Ingresar a QR Alias",
		Description:      "Gestiona tus paginas publicas, alias copiables y enlaces de pago desde un espacio privado.",
		LoginEndpoint:    "/qralias/api/auth/login",
		RegisterEndpoint: "/qralias/api/auth/register",
		StorageKey:       "qralias:token",
		HomePath:         "/qralias/user",
		LandingPath:      "/qralias",
	}))
}

func (h *Handler) userPage(w nethttp.ResponseWriter, r *nethttp.Request) {
	h.renderer.Render(w, "app.html", appPage("qralias-dashboard", "QR Alias - Panel", nil))
}

func (h *Handler) publicPage(w nethttp.ResponseWriter, r *nethttp.Request) {
	page, err := h.service.GetPublicPage(r.Context(), r.PathValue("publicID"))
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			nethttp.NotFound(w, r)
			return
		}
		h.logger.Error("qralias public page error", "error", err)
		httpx.WriteError(w, nethttp.StatusInternalServerError, "internal_error")
		return
	}

	h.renderer.Render(w, "app.html", appPage("qralias-public", page.Page.Title+" - QR Alias", withPublicPageImageURLs(page)))
}

type createPageRequest struct {
	Title         string `json:"title"`
	Description   string `json:"description"`
	WhatsappPhone string `json:"whatsapp_phone"`
}

func (h *Handler) createPage(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.userFromRequest(w, r)
	if !ok {
		return
	}

	var req createPageRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
		return
	}

	page, err := h.service.CreatePage(r.Context(), user.ID, req.Title, req.Description, req.WhatsappPhone)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusCreated, withPageImageURL(page))
}

func (h *Handler) listPages(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.userFromRequest(w, r)
	if !ok {
		return
	}

	pages, err := h.service.ListPages(r.Context(), user.ID)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, map[string]any{"pages": withPageImageURLs(pages)})
}

type updatePageRequest struct {
	Title         string `json:"title"`
	Description   string `json:"description"`
	WhatsappPhone string `json:"whatsapp_phone"`
}

func (h *Handler) updatePage(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.userFromRequest(w, r)
	if !ok {
		return
	}

	var req updatePageRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
		return
	}

	page, err := h.service.UpdatePage(r.Context(), user.ID, r.PathValue("pageID"), req.Title, req.Description, req.WhatsappPhone)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, withPageImageURL(page))
}

type updatePageLogoRequest struct {
	LogoUploadID string `json:"logo_upload_id"`
}

func (h *Handler) updatePageLogo(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.userFromRequest(w, r)
	if !ok {
		return
	}

	var req updatePageLogoRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
		return
	}

	if err := h.media.VerifyCompletedUpload(r.Context(), user.ID, req.LogoUploadID); err != nil {
		h.writeMediaError(w, err)
		return
	}

	page, err := h.service.UpdatePageLogo(r.Context(), user.ID, r.PathValue("pageID"), req.LogoUploadID)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, withPageImageURL(page))
}

func (h *Handler) deletePage(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.userFromRequest(w, r)
	if !ok {
		return
	}

	if err := h.service.DeletePage(r.Context(), user.ID, r.PathValue("pageID")); err != nil {
		h.writeError(w, err)
		return
	}

	w.WriteHeader(nethttp.StatusNoContent)
}

type addAliasRequest struct {
	Label       string `json:"label"`
	CopyValue   string `json:"copy_value"`
	DeepLinkURL string `json:"deep_link_url"`
	SortOrder   int    `json:"sort_order"`
}

func (h *Handler) listAliases(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.userFromRequest(w, r)
	if !ok {
		return
	}

	aliases, err := h.service.ListAliases(r.Context(), user.ID, r.PathValue("pageID"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, map[string]any{"aliases": aliases})
}

func (h *Handler) addAlias(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.userFromRequest(w, r)
	if !ok {
		return
	}

	var req addAliasRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
		return
	}

	alias, err := h.service.AddAlias(r.Context(), user.ID, r.PathValue("pageID"), req.Label, req.CopyValue, req.DeepLinkURL, req.SortOrder)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusCreated, alias)
}

func (h *Handler) updateAlias(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.userFromRequest(w, r)
	if !ok {
		return
	}

	var req addAliasRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
		return
	}

	alias, err := h.service.UpdateAlias(r.Context(), user.ID, r.PathValue("pageID"), r.PathValue("aliasID"), req.Label, req.CopyValue, req.DeepLinkURL, req.SortOrder)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, alias)
}

func (h *Handler) deleteAlias(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.userFromRequest(w, r)
	if !ok {
		return
	}

	if err := h.service.DeleteAlias(r.Context(), user.ID, r.PathValue("pageID"), r.PathValue("aliasID")); err != nil {
		h.writeError(w, err)
		return
	}

	w.WriteHeader(nethttp.StatusNoContent)
}

func (h *Handler) createImageUpload(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.userFromRequest(w, r)
	if !ok {
		return
	}

	var req mediaservice.ImageUploadRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
		return
	}
	req.ObjectPrefix = mediaservice.ObjectPrefixQRaliasLogos

	upload, err := h.media.CreateImageUpload(r.Context(), user.ID, req)
	if err != nil {
		h.writeMediaError(w, err)
		return
	}
	upload.UploadURL = qraliasUserUploadObjectURL(upload.Upload.ID)

	httpx.WriteJSON(w, nethttp.StatusCreated, upload)
}

func (h *Handler) completeImageUpload(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.userFromRequest(w, r)
	if !ok {
		return
	}

	upload, err := h.media.CompleteImageUpload(r.Context(), user.ID, r.PathValue("uploadID"))
	if err != nil {
		h.writeMediaError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, upload)
}

func (h *Handler) uploadImageObject(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.userFromRequest(w, r)
	if !ok {
		return
	}

	upload, err := h.media.UploadImageObject(r.Context(), user.ID, r.PathValue("uploadID"), r.Body, r.ContentLength)
	if err != nil {
		h.writeMediaError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, upload)
}

func (h *Handler) serveImage(w nethttp.ResponseWriter, r *nethttp.Request) {
	upload, reader, err := h.media.OpenCompletedImage(r.Context(), r.PathValue("uploadID"))
	if err != nil {
		h.writeMediaError(w, err)
		return
	}
	defer reader.Close()

	w.Header().Set("Content-Type", upload.ContentType)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	_, _ = io.Copy(w, reader)
}

func (h *Handler) createReceiptUpload(w nethttp.ResponseWriter, r *nethttp.Request) {
	page, err := h.service.GetPageByPublicID(r.Context(), r.PathValue("publicID"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	var req mediaservice.ImageUploadRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
		return
	}
	req.ObjectPrefix = mediaservice.ObjectPrefixQRaliasReceipts

	upload, err := h.media.CreateImageUpload(r.Context(), page.UserID, req)
	if err != nil {
		h.writeMediaError(w, err)
		return
	}
	upload.UploadURL = qraliasPublicReceiptUploadObjectURL(page.PublicID, upload.Upload.ID)

	httpx.WriteJSON(w, nethttp.StatusCreated, upload)
}

func (h *Handler) completeReceiptUpload(w nethttp.ResponseWriter, r *nethttp.Request) {
	page, err := h.service.GetPageByPublicID(r.Context(), r.PathValue("publicID"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	upload, err := h.media.CompleteImageUpload(r.Context(), page.UserID, r.PathValue("uploadID"))
	if err != nil {
		h.writeMediaError(w, err)
		return
	}

	receipt, err := h.service.CreateReceipt(r.Context(), page.UserID, page.ID, upload.ID)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusCreated, withReceiptURL(receipt))
}

func (h *Handler) uploadReceiptObject(w nethttp.ResponseWriter, r *nethttp.Request) {
	page, err := h.service.GetPageByPublicID(r.Context(), r.PathValue("publicID"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	upload, err := h.media.UploadImageObject(r.Context(), page.UserID, r.PathValue("uploadID"), r.Body, r.ContentLength)
	if err != nil {
		h.writeMediaError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, upload)
}

func (h *Handler) receiptPage(w nethttp.ResponseWriter, r *nethttp.Request) {
	receipt, err := h.service.GetActiveReceipt(r.Context(), r.PathValue("receiptID"))
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			nethttp.NotFound(w, r)
			return
		}
		h.writeError(w, err)
		return
	}

	h.renderer.Render(w, "app.html", appPage("qralias-receipt", "Comprobante - QR Alias", withReceiptURL(receipt)))
}

func (h *Handler) serveReceiptImage(w nethttp.ResponseWriter, r *nethttp.Request) {
	receipt, err := h.service.GetActiveReceipt(r.Context(), r.PathValue("receiptID"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	upload, reader, err := h.media.OpenCompletedImage(r.Context(), receipt.UploadID)
	if err != nil {
		h.writeMediaError(w, err)
		return
	}
	defer reader.Close()

	w.Header().Set("Content-Type", upload.ContentType)
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", receiptDownloadName(receipt)))
	_, _ = io.Copy(w, reader)
}

func (h *Handler) downloadReceipt(w nethttp.ResponseWriter, r *nethttp.Request) {
	receipt, err := h.service.GetActiveReceipt(r.Context(), r.PathValue("receiptID"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	upload, reader, err := h.media.OpenCompletedImage(r.Context(), receipt.UploadID)
	if err != nil {
		h.writeMediaError(w, err)
		return
	}
	defer reader.Close()

	w.Header().Set("Content-Type", upload.ContentType)
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", receiptDownloadName(receipt)))
	_, _ = io.Copy(w, reader)
}

func (h *Handler) listReceipts(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.userFromRequest(w, r)
	if !ok {
		return
	}

	receipts, err := h.service.ListReceipts(r.Context(), user.ID)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, map[string]any{"receipts": withReceiptURLs(receipts)})
}

func (h *Handler) deleteReceipt(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.userFromRequest(w, r)
	if !ok {
		return
	}

	receipt, err := h.service.DeleteReceipt(r.Context(), user.ID, r.PathValue("receiptID"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, withReceiptURL(receipt))
}

func (h *Handler) adminListPages(w nethttp.ResponseWriter, r *nethttp.Request) {
	user, ok := h.userFromRequest(w, r)
	if !ok {
		return
	}
	if !user.Role.IsAdmin() {
		httpx.WriteError(w, nethttp.StatusForbidden, "forbidden")
		return
	}

	pages, err := h.service.ListAllPages(r.Context())
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, nethttp.StatusOK, map[string]any{"pages": withPageImageURLs(pages)})
}

func (h *Handler) userFromRequest(w nethttp.ResponseWriter, r *nethttp.Request) (*iamentity.AuthenticatedUser, bool) {
	user, err := h.auth.Authenticate(r.Context(), iamentity.ProductQRalias, httpx.BearerToken(r))
	if err != nil {
		httpx.WriteError(w, nethttp.StatusUnauthorized, "unauthorized")
		return nil, false
	}
	return user, true
}

func (h *Handler) writeError(w nethttp.ResponseWriter, err error) {
	switch {
	case errors.Is(err, entity.ErrInvalidInput):
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_input")
	case errors.Is(err, entity.ErrNotFound):
		httpx.WriteError(w, nethttp.StatusNotFound, "not_found")
	case errors.Is(err, entity.ErrForbidden):
		httpx.WriteError(w, nethttp.StatusForbidden, "forbidden")
	case mediaservice.IsObjectStoreUnavailable(err):
		httpx.WriteError(w, nethttp.StatusServiceUnavailable, "object_store_unavailable")
	default:
		h.logger.Error("qralias handler error", "error", err)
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

func withPublicPageImageURLs(page *entity.PublicPage) *entity.PublicPage {
	if page == nil {
		return nil
	}
	page.Page = withPageImageURL(&page.Page)
	return page
}

func withPageImageURLs(pages []entity.Page) []entity.Page {
	for i := range pages {
		pages[i] = withPageImageURL(&pages[i])
	}
	return pages
}

func withPageImageURL(page *entity.Page) entity.Page {
	if page == nil {
		return entity.Page{}
	}
	page.LogoURL = qraliasImageURL(page.LogoUploadID)
	return *page
}

func qraliasImageURL(uploadID string) string {
	uploadID = strings.TrimSpace(uploadID)
	if uploadID == "" {
		return ""
	}
	return "/qralias/media/images/" + url.PathEscape(uploadID)
}

func qraliasUserUploadObjectURL(uploadID string) string {
	return "/qralias/api/user/uploads/images/" + url.PathEscape(strings.TrimSpace(uploadID)) + "/object"
}

func qraliasPublicReceiptUploadObjectURL(publicID string, uploadID string) string {
	return "/qralias/api/public/pages/" + url.PathEscape(strings.TrimSpace(publicID)) + "/receipts/uploads/" + url.PathEscape(strings.TrimSpace(uploadID)) + "/object"
}

func withReceiptURLs(receipts []entity.Receipt) []entity.Receipt {
	for i := range receipts {
		receipts[i] = withReceiptURL(&receipts[i])
	}
	return receipts
}

func withReceiptURL(receipt *entity.Receipt) entity.Receipt {
	if receipt == nil {
		return entity.Receipt{}
	}
	next := *receipt
	receiptID := url.PathEscape(strings.TrimSpace(next.ID))
	if receiptID == "" {
		return next
	}
	next.PublicURL = "/qralias/comprobantes/" + receiptID
	next.ImageURL = next.PublicURL + "/image"
	next.DownloadURL = next.PublicURL + "/download"
	return next
}

func receiptDownloadName(receipt *entity.Receipt) string {
	if receipt == nil || strings.TrimSpace(receipt.ID) == "" {
		return "comprobante.webp"
	}
	return "comprobante-" + strings.TrimSpace(receipt.ID) + ".webp"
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
