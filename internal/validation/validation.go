// Package validation provides input validation utilities.
package validation

import (
	"errors"
	"fmt"
	"regexp"
)

// AppNameValidationError represents an error when validating an application name.
type AppNameValidationError struct {
	Name   string
	Reason string
}

func (e *AppNameValidationError) Error() string {
	return fmt.Sprintf("invalid application name %q: %s", e.Name, e.Reason)
}

// AppNameRules returns a description of the application name validation rules.
func AppNameRules() string {
	return "application name must start with a lowercase letter and contain only lowercase letters, numbers, and hyphens"
}

// appNameRegex matches valid application names:
// - Must start with a lowercase letter
// - Can contain lowercase letters, numbers, and hyphens
var appNameRegex = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// ValidateAppName validates an application name according to the rules:
// - Must start with a lowercase letter
// - Can only contain lowercase alphanumeric characters and hyphens
// Returns nil if valid, or an AppNameValidationError if invalid.
func ValidateAppName(name string) error {
	if name == "" {
		return &AppNameValidationError{
			Name:   name,
			Reason: "name cannot be empty. " + AppNameRules(),
		}
	}

	if !appNameRegex.MatchString(name) {
		return &AppNameValidationError{
			Name:   name,
			Reason: AppNameRules(),
		}
	}

	return nil
}

// IsAppNameValidationError checks if an error is an AppNameValidationError.
func IsAppNameValidationError(err error) bool {
	var validationErr *AppNameValidationError
	return errors.As(err, &validationErr)
}
