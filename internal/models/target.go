package models

import (
	"regexp"
	"time"

	"gorm.io/gorm"
)

// ForwardTarget represents a forwarding destination
type ForwardTarget struct {
	ID        int       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"size:100;not null;uniqueIndex" json:"name" validate:"required,min=1,max=100"`
	Email     string    `gorm:"size:255;not null" json:"email" validate:"required,email,max=255"`
	Status    int       `gorm:"not null;default:1" json:"status" validate:"oneof=0 1"` // 1:enabled, 0:disabled
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for the ForwardTarget model
func (ForwardTarget) TableName() string {
	return "forward_targets"
}

// BeforeCreate is a GORM hook that runs before creating a target
func (ft *ForwardTarget) BeforeCreate(tx *gorm.DB) error {
	if ft.Status == 0 {
		ft.Status = 1 // Default to enabled
	}
	return nil
}

// BeforeSave is a GORM hook that runs before saving a target
func (ft *ForwardTarget) BeforeSave(tx *gorm.DB) error {
	return ft.ValidateEmail()
}

// ValidateEmail validates the email format
func (ft *ForwardTarget) ValidateEmail() error {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(ft.Email) {
		return gorm.ErrInvalidValue
	}
	return nil
}

// IsEnabled returns true if the target is enabled
func (ft *ForwardTarget) IsEnabled() bool {
	return ft.Status == 1
}

// Enable sets the target status to enabled
func (ft *ForwardTarget) Enable() {
	ft.Status = 1
}

// Disable sets the target status to disabled
func (ft *ForwardTarget) Disable() {
	ft.Status = 0
}
