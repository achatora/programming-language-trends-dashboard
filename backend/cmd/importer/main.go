package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"programming-language-trends/backend/internal/config"
	"programming-language-trends/backend/internal/database"
	"programming-language-trends/backend/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("load config", slog.String("error", err.Error()))
		os.Exit(1)
	}

	dataDir := flag.String("data-dir", cfg.DataDir, "directory containing CSV files")
	flag.Parse()

	ctx := context.Background()
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("open database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer database.Close(logger, db)

	if err := database.RunMigrations(ctx, db, "migrations"); err != nil {
		logger.Error("run migrations", slog.String("error", err.Error()))
		os.Exit(1)
	}

	importer := service.NewImporter(db)
	stats, err := importer.ImportAll(ctx, *dataDir)
	if err != nil {
		logger.Error("import data", slog.String("error", err.Error()))
		os.Exit(1)
	}

	for _, stat := range stats {
		logger.Info("import completed",
			slog.String("file", stat.FileName),
			slog.Int("imported", stat.Imported),
			slog.Int("updated", stat.Updated),
			slog.Int("skipped", stat.Skipped),
			slog.Int("rejected", stat.Rejected),
		)
	}
}
