package http

import (
	"context"
	"errors"
	"log/slog"
	nethttp "net/http"

	"github.com/sebarray/sebarraytech/internal/iam/entity"
	"github.com/sebarray/sebarraytech/internal/platform/httpx"
)

type AuthService interface {
	Register(ctx context.Context, product entity.Product, email string, password string) (*entity.AuthToken, error)
	Login(ctx context.Context, product entity.Product, email string, password string) (*entity.AuthToken, error)
	Authenticate(ctx context.Context, product entity.Product, token string) (*entity.AuthenticatedUser, error)
}

type Handler struct {
	service AuthService
	logger  *slog.Logger
}

func NewHandler(service AuthService, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterProductRoutes(mux *nethttp.ServeMux, product entity.Product) {
	base := "/" + string(product) + "/api"
	mux.HandleFunc("POST "+base+"/auth/register", h.register(product))
	mux.HandleFunc("POST "+base+"/auth/login", h.login(product))
	mux.HandleFunc("GET "+base+"/user/me", h.me(product))
}

type credentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) register(product entity.Product) nethttp.HandlerFunc {
	return func(w nethttp.ResponseWriter, r *nethttp.Request) {
		var req credentialsRequest
		if err := httpx.DecodeJSON(r, &req); err != nil {
			httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
			return
		}

		token, err := h.service.Register(r.Context(), product, req.Email, req.Password)
		if err != nil {
			h.writeAuthError(w, err)
			return
		}

		httpx.WriteJSON(w, nethttp.StatusCreated, token)
	}
}

func (h *Handler) login(product entity.Product) nethttp.HandlerFunc {
	return func(w nethttp.ResponseWriter, r *nethttp.Request) {
		var req credentialsRequest
		if err := httpx.DecodeJSON(r, &req); err != nil {
			httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request_body")
			return
		}

		token, err := h.service.Login(r.Context(), product, req.Email, req.Password)
		if err != nil {
			h.writeAuthError(w, err)
			return
		}

		httpx.WriteJSON(w, nethttp.StatusOK, token)
	}
}

func (h *Handler) me(product entity.Product) nethttp.HandlerFunc {
	return func(w nethttp.ResponseWriter, r *nethttp.Request) {
		user, err := h.service.Authenticate(r.Context(), product, httpx.BearerToken(r))
		if err != nil {
			h.writeAuthError(w, err)
			return
		}

		httpx.WriteJSON(w, nethttp.StatusOK, user)
	}
}

func (h *Handler) writeAuthError(w nethttp.ResponseWriter, err error) {
	switch {
	case errors.Is(err, entity.ErrInvalidRequest):
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_request")
	case errors.Is(err, entity.ErrInvalidProduct):
		httpx.WriteError(w, nethttp.StatusBadRequest, "invalid_product")
	case errors.Is(err, entity.ErrEmailInUse):
		httpx.WriteError(w, nethttp.StatusConflict, "email_in_use")
	case errors.Is(err, entity.ErrInvalidCredentials):
		httpx.WriteError(w, nethttp.StatusUnauthorized, "invalid_credentials")
	case errors.Is(err, entity.ErrUnauthorized):
		httpx.WriteError(w, nethttp.StatusUnauthorized, "unauthorized")
	case errors.Is(err, entity.ErrForbidden):
		httpx.WriteError(w, nethttp.StatusForbidden, "forbidden")
	default:
		h.logger.Error("auth handler error", "error", err)
		httpx.WriteError(w, nethttp.StatusInternalServerError, "internal_error")
	}
}
