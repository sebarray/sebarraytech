package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sebarray/sebarraytech/internal/iam"
	iamentity "github.com/sebarray/sebarraytech/internal/iam/entity"
	"github.com/sebarray/sebarraytech/internal/media"
	mediaservice "github.com/sebarray/sebarraytech/internal/media/service"
	"github.com/sebarray/sebarraytech/internal/menu"
	"github.com/sebarray/sebarraytech/internal/platform/config"
	"github.com/sebarray/sebarraytech/internal/platform/objectstore"
	"github.com/sebarray/sebarraytech/internal/platform/postgres"
	"github.com/sebarray/sebarraytech/internal/platform/web"
	"github.com/sebarray/sebarraytech/internal/portfolio"
	"github.com/sebarray/sebarraytech/internal/qralias"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		logger.Error("missing DATABASE_URL environment variable")
		os.Exit(1)
	}

	pool, err := postgres.NewPool(rootCtx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to connect to postgres", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	renderer, err := web.NewRenderer()
	if err != nil {
		logger.Error("failed to load web templates", "error", err)
		os.Exit(1)
	}

	store, err := objectstore.New(rootCtx, objectstore.Config{
		Endpoint:       cfg.MinIOEndpoint,
		PublicEndpoint: cfg.MinIOPublicEndpoint,
		AccessKey:      cfg.MinIOAccessKey,
		SecretKey:      cfg.MinIOSecretKey,
		UseSSL:         cfg.MinIOUseSSL,
		Region:         cfg.MinIORegion,
		Buckets:        []string{cfg.MediaBucket},
	})
	if err != nil {
		logger.Error("failed to connect to minio", "error", err)
		os.Exit(1)
	}

	iamModule := iam.NewModule(pool, logger)
	mediaModule := media.NewModule(pool, store, mediaservice.Config{
		MediaBucket: cfg.MediaBucket,
	})
	portfolioModule := portfolio.NewModule(renderer)
	qraliasModule := qralias.NewModule(pool, mediaModule.Service, iamModule.Service, renderer, logger)
	menuModule := menu.NewModule(pool, mediaModule.Service, iamModule.Service, renderer, logger)
	go receiptCleanupWorker(rootCtx, logger, qraliasModule.Service)

	mux := http.NewServeMux()
	web.RegisterDespojo(mux)
	mux.Handle("GET /static/", http.StripPrefix("/static/", renderer.StaticHandler()))
	mux.HandleFunc("GET /healthz", healthz)

	portfolioModule.Handler.RegisterRoutes(mux)
	iamModule.Handler.RegisterProductRoutes(mux, iamentity.ProductQRalias)
	iamModule.Handler.RegisterProductRoutes(mux, iamentity.ProductMenu)
	qraliasModule.Handler.RegisterRoutes(mux)
	menuModule.Handler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           loggingMiddleware(logger, mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-rootCtx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("graceful shutdown failed", "error", err)
		}
	}()

	logger.Info("sebarraytech api started", "addr", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("http server failed", "error", err)
		os.Exit(1)
	}

	logger.Info("sebarraytech api stopped")
}

func healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func loggingMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(recorder, r)

		logger.Info("http_request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.statusCode,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *statusRecorder) WriteHeader(statusCode int) {
	r.statusCode = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

type receiptCleaner interface {
	CleanupExpiredReceipts(ctx context.Context, limit int) (int, error)
}

func receiptCleanupWorker(ctx context.Context, logger *slog.Logger, cleaner receiptCleaner) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			deleted, err := cleaner.CleanupExpiredReceipts(ctx, 200)
			if err != nil {
				logger.Error("qralias receipt cleanup failed", "error", err, "deleted", deleted)
				continue
			}
			if deleted > 0 {
				logger.Info("qralias expired receipts cleaned", "deleted", deleted)
			}
		}
	}
}
