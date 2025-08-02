package validator

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
)

// ValidationError represents a validation error
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation error for field '%s': %s", e.Field, e.Message)
}

// ValidationErrors represents multiple validation errors
type ValidationErrors []ValidationError

func (e ValidationErrors) Error() string {
	if len(e) == 0 {
		return "no validation errors"
	}

	var messages []string
	for _, err := range e {
		messages = append(messages, err.Error())
	}
	return strings.Join(messages, "; ")
}

// HasErrors returns true if there are validation errors
func (e ValidationErrors) HasErrors() bool {
	return len(e) > 0
}

// Validator provides validation utilities
type Validator struct {
	errors ValidationErrors
}

// New creates a new validator instance
func New() *Validator {
	return &Validator{
		errors: make(ValidationErrors, 0),
	}
}

// AddError adds a validation error
func (v *Validator) AddError(field, message string) {
	v.errors = append(v.errors, ValidationError{
		Field:   field,
		Message: message,
	})
}

// HasErrors returns true if there are validation errors
func (v *Validator) HasErrors() bool {
	return v.errors.HasErrors()
}

// Errors returns all validation errors
func (v *Validator) Errors() ValidationErrors {
	return v.errors
}

// ValidateRequired validates that a field is not empty
func (v *Validator) ValidateRequired(field, value, fieldName string) {
	if strings.TrimSpace(value) == "" {
		v.AddError(field, fmt.Sprintf("%s is required", fieldName))
	}
}

// ValidateEmail validates email format
func (v *Validator) ValidateEmail(field, email, fieldName string) {
	if email == "" {
		return // Skip validation if empty (use ValidateRequired separately)
	}

	if _, err := mail.ParseAddress(email); err != nil {
		v.AddError(field, fmt.Sprintf("%s must be a valid email address", fieldName))
	}
}

// ValidateLength validates string length
func (v *Validator) ValidateLength(field, value, fieldName string, min, max int) {
	length := len(strings.TrimSpace(value))

	if min > 0 && length < min {
		v.AddError(field, fmt.Sprintf("%s must be at least %d characters long", fieldName, min))
	}

	if max > 0 && length > max {
		v.AddError(field, fmt.Sprintf("%s must be no more than %d characters long", fieldName, max))
	}
}

// ValidateRegex validates that a value matches a regex pattern
func (v *Validator) ValidateRegex(field, value, fieldName, pattern, errorMessage string) {
	if value == "" {
		return // Skip validation if empty (use ValidateRequired separately)
	}

	matched, err := regexp.MatchString(pattern, value)
	if err != nil {
		v.AddError(field, fmt.Sprintf("invalid regex pattern for %s validation", fieldName))
		return
	}

	if !matched {
		v.AddError(field, errorMessage)
	}
}

// ValidateStatus validates status field (0 or 1)
func (v *Validator) ValidateStatus(field string, status int, fieldName string) {
	if status != 0 && status != 1 {
		v.AddError(field, fmt.Sprintf("%s must be 0 (disabled) or 1 (enabled)", fieldName))
	}
}

// ValidateKeyword validates keyword format and constraints
func (v *Validator) ValidateKeyword(field, keyword string) {
	// Required validation
	v.ValidateRequired(field, keyword, "keyword")

	if keyword == "" {
		return // Skip further validation if empty
	}

	// Normalize for validation
	normalized := strings.TrimSpace(strings.ToLower(keyword))

	// Length validation
	v.ValidateLength(field, normalized, "keyword", 2, 50)

	// Format validation (alphanumeric, hyphens, underscores only)
	v.ValidateRegex(field, normalized, "keyword",
		`^[a-z0-9_-]+$`,
		"keyword must contain only lowercase letters, numbers, hyphens, and underscores")
}

// ValidateTargetName validates target name format and constraints
func (v *Validator) ValidateTargetName(field, name string) {
	// Required validation
	v.ValidateRequired(field, name, "target name")

	if name == "" {
		return // Skip further validation if empty
	}

	// Normalize for validation
	normalized := strings.TrimSpace(name)

	// Length validation
	v.ValidateLength(field, normalized, "target name", 2, 100)

	// Format validation (alphanumeric, spaces, hyphens, underscores only)
	v.ValidateRegex(field, normalized, "target name",
		`^[a-zA-Z0-9\s_-]+$`,
		"target name must contain only letters, numbers, spaces, hyphens, and underscores")
}

// ValidateID validates that an ID is positive
func (v *Validator) ValidateID(field string, id int, fieldName string) {
	if id <= 0 {
		v.AddError(field, fmt.Sprintf("%s must be a positive integer", fieldName))
	}
}
