package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/sebarray/sebarraytech/internal/platform/config"
	"github.com/sebarray/sebarraytech/internal/platform/migrate"
	"github.com/sebarray/sebarraytech/internal/platform/postgres"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		logger.Error("missing DATABASE_URL environment variable")
		os.Exit(1)
	}

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to connect to postgres", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	migrationsDir := envOrDefault("MIGRATIONS_DIR", "db/schema")
	switch command {
	case "up":
		if err := migrate.Up(ctx, pool, os.DirFS("."), migrationsDir); err != nil {
			logger.Error("migration failed", "error", err)
			os.Exit(1)
		}
		logger.Info("migrations applied")
	case "status":
		lines, err := migrate.Status(ctx, pool, os.DirFS("."), migrationsDir)
		if err != nil {
			logger.Error("migration status failed", "error", err)
			os.Exit(1)
		}
		for _, line := range lines {
			fmt.Println(line)
		}
	default:
		logger.Error("unknown command", "command", command)
		os.Exit(1)
	}
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
