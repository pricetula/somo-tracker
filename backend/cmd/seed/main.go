// Command seed populates global/reference tables in the database.
// It is designed to be idempotent: safe to re-run on an existing database.
// Run with: go run ./cmd/seed
// Requires DATABASE_URL environment variable.
package main

import (
	"context"
	"os"

	"somotracker/internal/platform/db"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/seed"
)

func main() {
	log := logger.New("info")

	ctx := context.Background()

	dbPool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Error(ctx, err, "failed to connect database")
		os.Exit(1)
	}
	defer dbPool.Close()

	if err := seed.Run(ctx, dbPool.StdlibDB, log); err != nil {
		log.Error(ctx, err, "seed failed")
		os.Exit(1)
	}

	log.Info(ctx, "seed completed successfully")
}
