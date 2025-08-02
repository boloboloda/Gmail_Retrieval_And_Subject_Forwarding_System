package models

import (
	"time"

	"gorm.io/gorm"
)

// Keyword represents a configured keyword for email matching
type Keywords struct {
	ID          int       `gorm:"primaryKey;autoIncrement" json:"id"`
	Keyword     string    `gorm:"size:100;not null;uniqueIndex" json:"keyword" validate:"required,min=1,max=100"`
	Description string    `gorm:"size:255" json:"description" validate:"max=255"`
	Status      int       `gorm:"not null;default:1" json:"status" validate:"oneof=0 1"` // 1:enabled, 0:disabled
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for the Keyword model
func (Keywords) TableName() string {
	return "keywords"
}

// BeforeCreate is a GORM hook that runs before creating a keyword
func (k *Keywords) BeforeCreate(tx *gorm.DB) error {
	if k.Status == 0 {
		k.Status = 1 // Default to enabled
	}
	return nil
}

// IsEnabled returns true if the keyword is enabled
func (k *Keywords) IsEnabled() bool {
	return k.Status == 1
}

// Enable sets the keyword status to enabled
func (k *Keywords) Enable() {
	k.Status = 1
}

// Disable sets the keyword status to disabled
func (k *Keywords) Disable() {
	k.Status = 0
}
