package http

import nethttp "net/http"

type Renderer interface {
	Render(w nethttp.ResponseWriter, name string, data any)
}

type Handler struct {
	renderer Renderer
}

func NewHandler(renderer Renderer) *Handler {
	return &Handler{renderer: renderer}
}

func (h *Handler) RegisterRoutes(mux *nethttp.ServeMux) {
	mux.HandleFunc("GET /", h.index)
	mux.HandleFunc("GET /kurokawa", h.kurokawa)
}

func (h *Handler) index(w nethttp.ResponseWriter, r *nethttp.Request) {
	if r.URL.Path != "/" {
		nethttp.NotFound(w, r)
		return
	}

	h.renderer.Render(w, "portfolio.html", nil)
}

func (h *Handler) kurokawa(w nethttp.ResponseWriter, r *nethttp.Request) {
	h.renderer.Render(w, "app.html", appPage("kurokawa-landing", "Kurokawa - Software Factory", nil))
}

func appPage(page string, title string, props any) map[string]any {
	return map[string]any{
		"Page":  page,
		"Title": title,
		"Props": props,
	}
}
