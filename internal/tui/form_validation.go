// Package tui provides the interactive terminal user interface.
package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/narvanalabs/narvana-cli/internal/api"
)

// FieldValidator validates a single form field value.
// Returns (valid, errorMessage).
type FieldValidator func(value string) (bool, string)

// FormFieldState tracks the state of a form field with validation.
// This implements Requirements 9.5, 9.6 for inline validation display.
type FormFieldState struct {
	Name        string         // Field identifier
	Label       string         // Display label
	Value       string         // Current value
	Placeholder string         // Placeholder text
	Validator   FieldValidator // Validation function
	Error       string         // Current error message
	Dirty       bool           // User has modified the field
	Touched     bool           // User has focused and left the field
	Required    bool           // Field is required
	Focused     bool           // Field currently has focus
}

// NewFormFieldState creates a new form field state.
func NewFormFieldState(name, label string, required bool) *FormFieldState {
	return &FormFieldState{
		Name:     name,
		Label:    label,
		Required: required,
	}
}

// SetValue sets the field value and marks it as dirty.
func (f *FormFieldState) SetValue(value string) {
	if f.Value != value {
		f.Value = value
		f.Dirty = true
	}
}

// SetFocused sets the focus state and marks as touched when losing focus.
func (f *FormFieldState) SetFocused(focused bool) {
	if f.Focused && !focused {
		// Losing focus - mark as touched
		f.Touched = true
	}
	f.Focused = focused
}

// Validate runs validation on the field and updates the error state.
// Returns true if the field is valid.
func (f *FormFieldState) Validate() bool {
	f.Error = ""

	// Check required first
	if f.Required && strings.TrimSpace(f.Value) == "" {
		f.Error = fmt.Sprintf("%s is required", f.Label)
		return false
	}

	// Run custom validator if present and value is not empty
	if f.Validator != nil && f.Value != "" {
		valid, msg := f.Validator(f.Value)
		if !valid {
			f.Error = msg
			return false
		}
	}

	return true
}

// ShouldShowError determines if the error should be displayed.
// Only show errors after field is touched and dirty, or if explicitly validated.
func (f *FormFieldState) ShouldShowError() bool {
	return f.Error != "" && (f.Touched || f.Dirty)
}

// IsValid returns true if the field has no validation errors.
func (f *FormFieldState) IsValid() bool {
	return f.Error == ""
}

// Reset clears the field state.
func (f *FormFieldState) Reset() {
	f.Value = ""
	f.Error = ""
	f.Dirty = false
	f.Touched = false
}

// ValidationError represents a validation error for a specific field.
// This implements Requirement 9.2 for field-specific error references.
type ValidationError struct {
	Field   string // Field name/identifier
	Message string // Error message
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// GetFieldName returns the field name for this error.
func (e *ValidationError) GetFieldName() string {
	return e.Field
}

// FormValidationState tracks validation state for an entire form.
type FormValidationState struct {
	Fields map[string]*FormFieldState
	Errors []ValidationError
}

// NewFormValidationState creates a new form validation state.
func NewFormValidationState() *FormValidationState {
	return &FormValidationState{
		Fields: make(map[string]*FormFieldState),
		Errors: []ValidationError{},
	}
}

// AddField adds a field to the form validation state.
func (s *FormValidationState) AddField(field *FormFieldState) {
	s.Fields[field.Name] = field
}

// GetField returns a field by name.
func (s *FormValidationState) GetField(name string) *FormFieldState {
	return s.Fields[name]
}

// ValidateAll validates all fields and returns true if all are valid.
func (s *FormValidationState) ValidateAll() bool {
	s.Errors = []ValidationError{}
	allValid := true

	for _, field := range s.Fields {
		if !field.Validate() {
			allValid = false
			s.Errors = append(s.Errors, ValidationError{
				Field:   field.Name,
				Message: field.Error,
			})
		}
	}

	return allValid
}

// GetErrors returns all current validation errors.
func (s *FormValidationState) GetErrors() []ValidationError {
	return s.Errors
}

// HasErrors returns true if there are any validation errors.
func (s *FormValidationState) HasErrors() bool {
	return len(s.Errors) > 0
}

// GetErrorForField returns the error message for a specific field.
func (s *FormValidationState) GetErrorForField(fieldName string) string {
	for _, err := range s.Errors {
		if err.Field == fieldName {
			return err.Message
		}
	}
	return ""
}

// IsDirty returns true if any field has been modified.
func (s *FormValidationState) IsDirty() bool {
	for _, field := range s.Fields {
		if field.Dirty {
			return true
		}
	}
	return false
}


// SourceStrategyCompatibility checks if source type and build strategy are compatible.
// This implements Requirements 9.4, 9.7 for source-strategy compatibility warnings.
type SourceStrategyCompatibility struct {
	Compatible bool
	Warning    string
}

// CheckSourceStrategyCompatibility checks if source type and strategy are compatible.
// Returns a warning if they are incompatible.
func CheckSourceStrategyCompatibility(sourceType api.SourceType, strategy api.BuildStrategy) SourceStrategyCompatibility {
	// Image source is incompatible with auto-* strategies
	if sourceType == api.SourceTypeImage {
		switch strategy {
		case api.BuildStrategyAutoGo,
			api.BuildStrategyAutoRust,
			api.BuildStrategyAutoNode,
			api.BuildStrategyAutoPython,
			api.BuildStrategyAuto:
			return SourceStrategyCompatibility{
				Compatible: false,
				Warning:    fmt.Sprintf("Image source is incompatible with %s strategy. Auto-* strategies require a git repository to build from source.", strategy),
			}
		case api.BuildStrategyDockerfile, api.BuildStrategyNixpacks:
			return SourceStrategyCompatibility{
				Compatible: false,
				Warning:    fmt.Sprintf("Image source is incompatible with %s strategy. %s requires a git repository with build files.", strategy, strategy),
			}
		case api.BuildStrategyFlake:
			return SourceStrategyCompatibility{
				Compatible: false,
				Warning:    "Image source is incompatible with flake strategy. Use a flake URI or git repository instead.",
			}
		}
	}

	// Flake source should use flake strategy
	if sourceType == api.SourceTypeFlake {
		switch strategy {
		case api.BuildStrategyAutoGo,
			api.BuildStrategyAutoRust,
			api.BuildStrategyAutoNode,
			api.BuildStrategyAutoPython,
			api.BuildStrategyAuto,
			api.BuildStrategyDockerfile,
			api.BuildStrategyNixpacks:
			return SourceStrategyCompatibility{
				Compatible: false,
				Warning:    fmt.Sprintf("Flake source is incompatible with %s strategy. Flake sources should use the flake strategy.", strategy),
			}
		}
	}

	return SourceStrategyCompatibility{
		Compatible: true,
		Warning:    "",
	}
}

// IsAutoStrategy returns true if the strategy is an auto-* strategy.
func IsAutoStrategy(strategy api.BuildStrategy) bool {
	switch strategy {
	case api.BuildStrategyAutoGo,
		api.BuildStrategyAutoRust,
		api.BuildStrategyAutoNode,
		api.BuildStrategyAutoPython,
		api.BuildStrategyAuto:
		return true
	default:
		return false
	}
}

// InlineErrorStyle returns the style for inline error display.
var InlineErrorStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("196")).
	Italic(true).
	PaddingLeft(2)

// RenderInlineError renders an inline error message for a field.
// This implements Requirement 9.6 for inline validation display.
func RenderInlineError(field *FormFieldState) string {
	if !field.ShouldShowError() {
		return ""
	}
	return InlineErrorStyle.Render("⚠ " + field.Error)
}

// RenderFieldWithValidation renders a form field with inline validation error.
func RenderFieldWithValidation(field *FormFieldState, inputView string, labelStyle lipgloss.Style) string {
	var b strings.Builder

	label := field.Label
	if field.Required {
		label += " *"
	}

	b.WriteString(labelStyle.Render(label))
	b.WriteString(": ")
	b.WriteString(inputView)

	if field.ShouldShowError() {
		b.WriteString("\n")
		b.WriteString(RenderInlineError(field))
	}

	return b.String()
}

// Common validators

// ValidateNotEmpty returns a validator that checks if a value is not empty.
func ValidateNotEmpty(fieldLabel string) FieldValidator {
	return func(value string) (bool, string) {
		if strings.TrimSpace(value) == "" {
			return false, fmt.Sprintf("%s cannot be empty", fieldLabel)
		}
		return true, ""
	}
}

// ValidatePositiveInt returns a validator that checks if a value is a positive integer.
func ValidatePositiveInt(fieldLabel string) FieldValidator {
	return func(value string) (bool, string) {
		var num int
		_, err := fmt.Sscanf(value, "%d", &num)
		if err != nil {
			return false, fmt.Sprintf("%s must be a valid number", fieldLabel)
		}
		if num < 0 {
			return false, fmt.Sprintf("%s must be a non-negative integer", fieldLabel)
		}
		return true, ""
	}
}

// ValidatePort returns a validator that checks if a value is a valid port number.
func ValidatePort(fieldLabel string) FieldValidator {
	return func(value string) (bool, string) {
		var port int
		_, err := fmt.Sscanf(value, "%d", &port)
		if err != nil {
			return false, fmt.Sprintf("%s must be a valid port number", fieldLabel)
		}
		if port < 1 || port > 65535 {
			return false, fmt.Sprintf("%s must be between 1 and 65535", fieldLabel)
		}
		return true, ""
	}
}

// ValidateBuildStrategy returns a validator for build strategy values.
func ValidateBuildStrategyValue() FieldValidator {
	return func(value string) (bool, string) {
		if !api.IsValidBuildStrategy(value) {
			validStrategies := api.ValidBuildStrategies()
			strategyNames := make([]string, len(validStrategies))
			for i, s := range validStrategies {
				strategyNames[i] = string(s)
			}
			return false, fmt.Sprintf("Invalid build strategy. Valid options: %s", strings.Join(strategyNames, ", "))
		}
		return true, ""
	}
}
