// Command seed populates global/reference tables in the database.
// It is designed to be idempotent: safe to re-run on an existing database.
// Run with: go run ./cmd/seed
// Requires DATABASE_URL environment variable.
package main

import (
	"context"
	"log/slog"
	"os"

	"somotracker/internal/platform/db"
	"somotracker/internal/platform/seed"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	ctx := context.Background()

	dbPool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Error("failed to connect database", "err", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	if err := seed.Run(ctx, dbPool.StdlibDB, log); err != nil {
		log.Error("seed failed", "err", err)
		os.Exit(1)
	}

	log.Info("seed completed successfully")
}
