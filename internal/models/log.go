package models

import (
	"time"
)

// ForwardLog represents a record of email processing activity
type ForwardLog struct {
	ID              int       `gorm:"primaryKey;autoIncrement" json:"id"`
	OriginalSubject string    `gorm:"size:512;not null" json:"original_subject" validate:"required,max=512"`
	Keyword         string    `gorm:"size:100" json:"keyword" validate:"max=100"`
	TargetName      string    `gorm:"size:100" json:"target_name" validate:"max=100"`
	TargetEmail     string    `gorm:"size:255" json:"target_email" validate:"email,max=255"`
	ForwardStatus   int       `gorm:"not null" json:"forward_status" validate:"oneof=0 1"` // 1:success, 0:failure
	ErrorMessage    string    `gorm:"type:text" json:"error_message"`
	CreatedAt       time.Time `json:"created_at"`
}

// TableName returns the table name for the ForwardLog model
func (ForwardLog) TableName() string {
	return "forward_logs"
}

// IsSuccess returns true if the forwarding was successful
func (fl *ForwardLog) IsSuccess() bool {
	return fl.ForwardStatus == 1
}

// MarkSuccess sets the forward status to success
func (fl *ForwardLog) MarkSuccess() {
	fl.ForwardStatus = 1
	fl.ErrorMessage = ""
}

// MarkFailure sets the forward status to failure with error message
func (fl *ForwardLog) MarkFailure(errorMsg string) {
	fl.ForwardStatus = 0
	fl.ErrorMessage = errorMsg
}

// LogEntry represents the data needed to create a log entry
type LogEntry struct {
	OriginalSubject string
	Keyword         string
	TargetName      string
	TargetEmail     string
	Success         bool
	ErrorMessage    string
}

// NewForwardLog creates a new ForwardLog from a LogEntry
func NewForwardLog(entry LogEntry) *ForwardLog {
	log := &ForwardLog{
		OriginalSubject: entry.OriginalSubject,
		Keyword:         entry.Keyword,
		TargetName:      entry.TargetName,
		TargetEmail:     entry.TargetEmail,
		CreatedAt:       time.Now(),
	}

	if entry.Success {
		log.MarkSuccess()
	} else {
		log.MarkFailure(entry.ErrorMessage)
	}

	return log
}
