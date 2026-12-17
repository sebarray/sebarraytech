package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
)

//go:embed templates/*.html static despojo
var assets embed.FS

type Renderer struct {
	templates *template.Template
}

func NewRenderer() (*Renderer, error) {
	templates, err := template.New("").
		Funcs(template.FuncMap{
			"json":  jsonForTemplate,
			"money": money,
		}).
		ParseFS(assets, "templates/*.html")
	if err != nil {
		return nil, err
	}

	return &Renderer{templates: templates}, nil
}

func (r *Renderer) Render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := r.templates.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, "template_error", http.StatusInternalServerError)
	}
}

func (r *Renderer) StaticHandler() http.Handler {
	staticFS, err := fs.Sub(assets, "static")
	if err != nil {
		return http.NotFoundHandler()
	}
	return http.FileServer(http.FS(staticFS))
}

func RegisterDespojo(mux *http.ServeMux) {
	files, err := fs.Sub(assets, "despojo")
	if err != nil {
		panic(err)
	}
	const prefix = "/zeze/despojo/"
	mux.Handle("GET "+prefix, http.StripPrefix(prefix, http.FileServerFS(files)))
}

func money(cents int) string {
	return fmt.Sprintf("$%.2f", float64(cents)/100)
}

func jsonForTemplate(value any) template.JS {
	data, err := json.Marshal(value)
	if err != nil {
		return template.JS("{}")
	}
	return template.JS(data)
}
