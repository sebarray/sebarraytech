package media

import (
	"github.com/jackc/pgx/v5/pgxpool"
	mediapostgres "github.com/sebarray/sebarraytech/internal/media/repository/postgres"
	"github.com/sebarray/sebarraytech/internal/media/service"
)

type Module struct {
	Repository *mediapostgres.Repository
	Service    *service.MediaService
}

func NewModule(pool *pgxpool.Pool, store service.ObjectStore, cfg service.Config) *Module {
	repo := mediapostgres.NewRepository(pool)
	svc := service.New(repo, store, cfg)

	return &Module{
		Repository: repo,
		Service:    svc,
	}
}
