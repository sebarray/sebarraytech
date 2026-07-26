package menu

import (
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	iamservice "github.com/sebarray/sebarraytech/internal/iam/service"
	mediaservice "github.com/sebarray/sebarraytech/internal/media/service"
	menuhttp "github.com/sebarray/sebarraytech/internal/menu/handler/http"
	menupostgres "github.com/sebarray/sebarraytech/internal/menu/repository/postgres"
	"github.com/sebarray/sebarraytech/internal/menu/service"
)

type Module struct {
	Repository *menupostgres.Repository
	Service    *service.MenuService
	Handler    *menuhttp.Handler
}

type PageRenderer interface {
	menuhttp.Renderer
}

func NewModule(pool *pgxpool.Pool, media *mediaservice.MediaService, auth *iamservice.AuthService, renderer PageRenderer, logger *slog.Logger) *Module {
	repo := menupostgres.NewRepository(pool)
	svc := service.New(repo)
	handler := menuhttp.NewHandler(svc, media, auth, renderer, logger.With("module", "menu_handler"))

	return &Module{
		Repository: repo,
		Service:    svc,
		Handler:    handler,
	}
}
