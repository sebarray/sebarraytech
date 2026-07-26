package iam

import (
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	iamhttp "github.com/sebarray/sebarraytech/internal/iam/handler/http"
	iampostgres "github.com/sebarray/sebarraytech/internal/iam/repository/postgres"
	"github.com/sebarray/sebarraytech/internal/iam/service"
)

type Module struct {
	Repository *iampostgres.Repository
	Service    *service.AuthService
	Handler    *iamhttp.Handler
}

func NewModule(pool *pgxpool.Pool, logger *slog.Logger) *Module {
	repo := iampostgres.NewRepository(pool)
	svc := service.New(repo)
	handler := iamhttp.NewHandler(svc, logger.With("module", "iam_handler"))

	return &Module{
		Repository: repo,
		Service:    svc,
		Handler:    handler,
	}
}
