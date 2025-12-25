package main

import (
	"context"
	"log"
	"os"

	"chat_service/internal/config"
	"chat_service/internal/migrations"
	"chat_service/internal/repository"
	"chat_service/pkg/logger"
)

func main() {
	ctx := context.Background()

	ctx, err := logger.New(ctx)
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}

	lg := logger.GetLoggerFromContext(ctx)

	cfg, err := config.New(ctx)
	if err != nil {
		lg.Error(ctx, "failed to load config", "error", err)
		os.Exit(1)
	}

	db, err := repository.New(&cfg.Config)
	if err != nil {
		lg.Error(ctx, "failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	migrator := migrations.NewWithLogger(db.Pool, "migrations", lg)
	if err := migrator.Up(ctx); err != nil {
		lg.Error(ctx, "failed to apply migrations", "error", err)
		os.Exit(1)
	}

	lg.Info(ctx, "migrations applied successfully")
}







