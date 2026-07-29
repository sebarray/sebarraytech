package qralias

import (
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	iamservice "github.com/sebarray/sebarraytech/internal/iam/service"
	mediaservice "github.com/sebarray/sebarraytech/internal/media/service"
	qraliashttp "github.com/sebarray/sebarraytech/internal/qralias/handler/http"
	qraliaspostgres "github.com/sebarray/sebarraytech/internal/qralias/repository/postgres"
	"github.com/sebarray/sebarraytech/internal/qralias/service"
)

type Module struct {
	Repository *qraliaspostgres.Repository
	Service    *service.QRaliasService
	Handler    *qraliashttp.Handler
}

type PageRenderer interface {
	qraliashttp.Renderer
}

func NewModule(pool *pgxpool.Pool, media *mediaservice.MediaService, auth *iamservice.AuthService, renderer PageRenderer, logger *slog.Logger) *Module {
	repo := qraliaspostgres.NewRepository(pool)
	svc := service.New(repo, media)
	handler := qraliashttp.NewHandler(svc, media, auth, renderer, logger.With("module", "qralias_handler"))

	return &Module{
		Repository: repo,
		Service:    svc,
		Handler:    handler,
	}
}
