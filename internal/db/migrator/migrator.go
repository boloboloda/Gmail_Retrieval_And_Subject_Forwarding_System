package migrator

import (
	"context"
	"log"

	"gmail-system/internal/db"
	"gmail-system/internal/models"
)

func Migrate() {
	// Migrate gmail system models
	if err := models.AutoMigrate(db.DB(context.Background())); err != nil {
		log.Fatalf("[MySQL] auto migrate gmail models failed: %v\n", err)
	}

	// Create additional indexes for performance
	if err := models.CreateIndexes(db.DB(context.Background())); err != nil {
		log.Fatalf("[MySQL] create indexes failed: %v\n", err)
	}

	log.Printf("[MySQL] auto migrate success\n")
}
