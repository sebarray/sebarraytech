package portfolio

import portfoliohttp "github.com/sebarray/sebarraytech/internal/portfolio/handler/http"

type Module struct {
	Handler *portfoliohttp.Handler
}

type Renderer interface {
	portfoliohttp.Renderer
}

func NewModule(renderer Renderer) *Module {
	return &Module{
		Handler: portfoliohttp.NewHandler(renderer),
	}
}
