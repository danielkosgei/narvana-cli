// Package errors provides structured error types for the Narvana CLI.
package errors

import (
	"fmt"
)

// ErrorCode represents the type of CLI error.
type ErrorCode int

const (
	ErrUnknown ErrorCode = iota + 1
	ErrConnection
	ErrAuthentication
	ErrNotFound
	ErrValidation
	ErrRateLimit
	ErrConflict
	ErrInternal
)

// String returns the string representation of an error code.
func (c ErrorCode) String() string {
	switch c {
	case ErrUnknown:
		return "unknown"
	case ErrConnection:
		return "connection"
	case ErrAuthentication:
		return "authentication"
	case ErrNotFound:
		return "not_found"
	case ErrValidation:
		return "validation"
	case ErrRateLimit:
		return "rate_limit"
	case ErrConflict:
		return "conflict"
	case ErrInternal:
		return "internal"
	default:
		return "unknown"
	}
}

// CLIError represents a structured error from the CLI.
type CLIError struct {
	Code    ErrorCode
	Message string
	Details string
	Hint    string
}

// Error implements the error interface.
func (e *CLIError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s", e.Message, e.Details)
	}
	return e.Message
}


// ExitCode returns the appropriate exit code for this error.
// All error exit codes are non-zero as per Requirements 6.3.
func (e *CLIError) ExitCode() int {
	switch e.Code {
	case ErrConnection:
		return 2
	case ErrAuthentication:
		return 3
	case ErrNotFound:
		return 4
	case ErrValidation:
		return 5
	case ErrRateLimit:
		return 6
	case ErrConflict:
		return 7
	case ErrInternal:
		return 8
	default:
		// ErrUnknown and any other codes return 1
		return 1
	}
}

// Format returns a human-readable formatted error message with hints.
func (e *CLIError) Format() string {
	var result string
	result = fmt.Sprintf("Error: %s", e.Message)
	if e.Details != "" {
		result += fmt.Sprintf("\nDetails: %s", e.Details)
	}
	if e.Hint != "" {
		result += fmt.Sprintf("\nHint: %s", e.Hint)
	}
	return result
}

// NewError creates a new CLIError with the given code and message.
func NewError(code ErrorCode, message string) *CLIError {
	return &CLIError{
		Code:    code,
		Message: message,
	}
}

// NewErrorWithDetails creates a new CLIError with details.
func NewErrorWithDetails(code ErrorCode, message, details string) *CLIError {
	return &CLIError{
		Code:    code,
		Message: message,
		Details: details,
	}
}

// NewErrorWithHint creates a new CLIError with a hint.
func NewErrorWithHint(code ErrorCode, message, hint string) *CLIError {
	return &CLIError{
		Code:    code,
		Message: message,
		Hint:    hint,
	}
}

// NewFullError creates a new CLIError with all fields.
func NewFullError(code ErrorCode, message, details, hint string) *CLIError {
	return &CLIError{
		Code:    code,
		Message: message,
		Details: details,
		Hint:    hint,
	}
}


// Common error constructors for specific error types

// NewConnectionError creates a connection error with the attempted URL.
// Validates: Requirements 7.1
func NewConnectionError(url string) *CLIError {
	return &CLIError{
		Code:    ErrConnection,
		Message: fmt.Sprintf("unable to connect to %s", url),
		Hint:    "Check your network connection and API URL",
	}
}

// NewAuthenticationError creates an authentication error.
// Validates: Requirements 7.2
func NewAuthenticationError() *CLIError {
	return &CLIError{
		Code:    ErrAuthentication,
		Message: "authentication failed",
		Hint:    "Run `narvana login` to authenticate",
	}
}

// NewNotFoundError creates a not-found error with resource type and identifier.
// Validates: Requirements 7.3
func NewNotFoundError(resourceType, identifier string) *CLIError {
	return &CLIError{
		Code:    ErrNotFound,
		Message: fmt.Sprintf("%s '%s' not found", resourceType, identifier),
		Hint:    "Check the name and try again",
	}
}

// NewValidationError creates a validation error with field and reason.
// Validates: Requirements 7.4 (general validation)
func NewValidationError(field, reason string) *CLIError {
	return &CLIError{
		Code:    ErrValidation,
		Message: fmt.Sprintf("invalid %s: %s", field, reason),
	}
}

// NewRateLimitError creates a rate limit error with retry information.
// Validates: Requirements 7.4
func NewRateLimitError(retryAfterSeconds int) *CLIError {
	return &CLIError{
		Code:    ErrRateLimit,
		Message: fmt.Sprintf("rate limited. Retry after %ds", retryAfterSeconds),
		Hint:    "Wait and try again",
	}
}

// NewUnexpectedError creates an unexpected error with instructions to report.
// Validates: Requirements 7.5
func NewUnexpectedError(details string) *CLIError {
	return &CLIError{
		Code:    ErrUnknown,
		Message: "an unexpected error occurred",
		Details: details,
		Hint:    "If this persists, please report the issue",
	}
}

// NewInternalError creates an internal error.
func NewInternalError(message string) *CLIError {
	return &CLIError{
		Code:    ErrInternal,
		Message: message,
		Hint:    "If this persists, please report the issue",
	}
}

// NewConflictError creates a conflict error.
func NewConflictError(message string) *CLIError {
	return &CLIError{
		Code:    ErrConflict,
		Message: message,
	}
}

// IsCLIError checks if an error is a CLIError.
func IsCLIError(err error) bool {
	_, ok := err.(*CLIError)
	return ok
}

// GetExitCode returns the exit code for an error.
// Returns 1 for non-CLIError errors, or the specific exit code for CLIErrors.
func GetExitCode(err error) int {
	if err == nil {
		return 0
	}
	if cliErr, ok := err.(*CLIError); ok {
		return cliErr.ExitCode()
	}
	return 1
}

// FormatError formats any error for display.
// If it's a CLIError, uses the Format method; otherwise wraps in a generic message.
func FormatError(err error) string {
	if err == nil {
		return ""
	}
	if cliErr, ok := err.(*CLIError); ok {
		return cliErr.Format()
	}
	return fmt.Sprintf("Error: %s", err.Error())
}
