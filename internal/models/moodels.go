package models

import (
	"gorm.io/gorm"
)

// AllModels returns a slice of all model structs for migration
func AllModels() []any {
	return []any{
		&Keywords{},
		&ForwardTarget{},
		&ForwardLog{},
	}
}

// AutoMigrate runs database migrations for all models
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(AllModels()...)
}

// CreateIndexes creates additional database indexes for performance
func CreateIndexes(db *gorm.DB) error {
	indexes := []struct {
		name  string
		table string
		sql   string
	}{
		{"idx_keywords_keyword", "keywords", "CREATE INDEX idx_keywords_keyword ON keywords(keyword)"},
		{"idx_forward_targets_name", "forward_targets", "CREATE INDEX idx_forward_targets_name ON forward_targets(name)"},
		{"idx_forward_logs_created_at", "forward_logs", "CREATE INDEX idx_forward_logs_created_at ON forward_logs(created_at)"},
		{"idx_forward_logs_keyword", "forward_logs", "CREATE INDEX idx_forward_logs_keyword ON forward_logs(keyword)"},
		{"idx_forward_logs_status", "forward_logs", "CREATE INDEX idx_forward_logs_status ON forward_logs(forward_status)"},
	}

	for _, idx := range indexes {
		// Check if index exists
		var count int64
		err := db.Raw("SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND index_name = ?", idx.name).Scan(&count).Error
		if err != nil {
			return err
		}

		// Create index if it doesn't exist
		if count == 0 {
			if err := db.Exec(idx.sql).Error; err != nil {
				return err
			}
		}
	}

	return nil
}
