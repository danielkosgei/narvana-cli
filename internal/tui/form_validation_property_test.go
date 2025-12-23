package tui

import (
	"strings"
	"testing"

	"github.com/narvanalabs/narvana-cli/internal/api"
	"pgregory.net/rapid"
)

// **Feature: tui-api-alignment, Property 19: Inline Validation Display**
// **Validates: Requirements 9.6**
// For any form field that has been touched and has a validation error,
// the error SHALL be displayed inline below the field.
func TestInlineValidationDisplay(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a field name and label
		fieldName := rapid.StringMatching(`[a-z][a-z_]{2,10}`).Draw(t, "fieldName")
		fieldLabel := rapid.StringMatching(`[A-Z][a-zA-Z ]{2,15}`).Draw(t, "fieldLabel")

		// Generate a value that will fail validation (empty for required field)
		isRequired := rapid.Bool().Draw(t, "isRequired")

		// Create a form field state
		field := NewFormFieldState(fieldName, fieldLabel, isRequired)

		// Generate touched and dirty states
		isTouched := rapid.Bool().Draw(t, "isTouched")
		isDirty := rapid.Bool().Draw(t, "isDirty")

		field.Touched = isTouched
		field.Dirty = isDirty

		// For required fields with empty value, validation should fail
		if isRequired {
			field.Value = "" // Empty value for required field
			field.Validate()

			// Property: If field is touched or dirty AND has an error, ShouldShowError returns true
			if (isTouched || isDirty) && field.Error != "" {
				if !field.ShouldShowError() {
					t.Fatalf("ShouldShowError() should return true for touched/dirty field with error. "+
						"touched=%v, dirty=%v, error=%q", isTouched, isDirty, field.Error)
				}

				// Property: RenderInlineError should return non-empty string with error
				rendered := RenderInlineError(field)
				if rendered == "" {
					t.Fatalf("RenderInlineError() should return non-empty string for field with error. "+
						"error=%q", field.Error)
				}

				// Property: Rendered error should contain the error message
				if !strings.Contains(rendered, field.Error) {
					t.Fatalf("RenderInlineError() should contain the error message. "+
						"rendered=%q, error=%q", rendered, field.Error)
				}
			}

			// Property: If field is NOT touched AND NOT dirty, ShouldShowError returns false
			if !isTouched && !isDirty {
				if field.ShouldShowError() {
					t.Fatalf("ShouldShowError() should return false for untouched and not dirty field. "+
						"touched=%v, dirty=%v", isTouched, isDirty)
				}
			}
		}
	})
}

// TestInlineValidationDisplayWithCustomValidator tests inline validation with custom validators.
func TestInlineValidationDisplayWithCustomValidator(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		fieldName := rapid.StringMatching(`[a-z][a-z_]{2,10}`).Draw(t, "fieldName")
		fieldLabel := rapid.StringMatching(`[A-Z][a-zA-Z ]{2,15}`).Draw(t, "fieldLabel")

		// Create field with a validator that always fails for non-empty values starting with 'x'
		field := NewFormFieldState(fieldName, fieldLabel, false)
		field.Validator = func(value string) (bool, string) {
			if strings.HasPrefix(value, "x") {
				return false, "Value cannot start with 'x'"
			}
			return true, ""
		}

		// Generate a value that starts with 'x' to trigger validation error
		invalidValue := "x" + rapid.StringMatching(`[a-z]{1,10}`).Draw(t, "suffix")
		field.SetValue(invalidValue)
		field.Touched = true

		// Validate the field
		isValid := field.Validate()

		// Property: Validation should fail for values starting with 'x'
		if isValid {
			t.Fatalf("Validate() should return false for value starting with 'x'. value=%q", invalidValue)
		}

		// Property: Error should be set
		if field.Error == "" {
			t.Fatalf("Error should be set after failed validation. value=%q", invalidValue)
		}

		// Property: ShouldShowError should return true for touched field with error
		if !field.ShouldShowError() {
			t.Fatalf("ShouldShowError() should return true for touched field with error")
		}

		// Property: Inline error should be rendered
		rendered := RenderInlineError(field)
		if rendered == "" {
			t.Fatalf("RenderInlineError() should return non-empty string")
		}
	})
}

// **Feature: tui-api-alignment, Property 10: Validation Error Field Reference**
// **Validates: Requirements 9.2**
// For any validation error, the error message SHALL reference the specific field that failed validation.
func TestValidationErrorFieldReference(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate multiple field names
		numFields := rapid.IntRange(1, 5).Draw(t, "numFields")
		fieldNames := make([]string, numFields)
		for i := 0; i < numFields; i++ {
			fieldNames[i] = rapid.StringMatching(`[a-z][a-z_]{2,10}`).Draw(t, "fieldName")
		}

		// Create form validation state
		formState := NewFormValidationState()

		// Add fields - some required, some not
		for i, name := range fieldNames {
			isRequired := rapid.Bool().Draw(t, "isRequired")
			field := NewFormFieldState(name, "Label "+name, isRequired)

			// Leave required fields empty to trigger validation errors
			if isRequired {
				field.Value = ""
			} else {
				field.Value = rapid.StringMatching(`[a-z]{1,10}`).Draw(t, "value")
			}

			formState.AddField(field)
			_ = i // suppress unused variable warning
		}

		// Validate all fields
		formState.ValidateAll()

		// Property: Each validation error should reference a specific field
		for _, err := range formState.GetErrors() {
			// Error should have a non-empty field reference
			if err.Field == "" {
				t.Fatalf("ValidationError should have a non-empty Field. error=%v", err)
			}

			// Error should have a non-empty message
			if err.Message == "" {
				t.Fatalf("ValidationError should have a non-empty Message. field=%s", err.Field)
			}

			// The field should exist in the form
			field := formState.GetField(err.Field)
			if field == nil {
				t.Fatalf("ValidationError references non-existent field. field=%s", err.Field)
			}

			// The error message should match the field's error
			if field.Error != err.Message {
				t.Fatalf("ValidationError message should match field error. "+
					"field=%s, errMessage=%q, fieldError=%q", err.Field, err.Message, field.Error)
			}
		}
	})
}

// **Feature: tui-api-alignment, Property 11: Source-Strategy Compatibility Warning**
// **Validates: Requirements 9.4**
// For any service configuration where source type is "image" and build strategy is an auto-* strategy,
// the validation SHALL produce a warning.
func TestSourceStrategyCompatibilityWarning(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a source type
		sourceTypes := []api.SourceType{api.SourceTypeGit, api.SourceTypeFlake, api.SourceTypeImage}
		sourceTypeIdx := rapid.IntRange(0, len(sourceTypes)-1).Draw(t, "sourceTypeIdx")
		sourceType := sourceTypes[sourceTypeIdx]

		// Generate a build strategy
		strategies := api.ValidBuildStrategies()
		strategyIdx := rapid.IntRange(0, len(strategies)-1).Draw(t, "strategyIdx")
		strategy := strategies[strategyIdx]

		// Check compatibility
		result := CheckSourceStrategyCompatibility(sourceType, strategy)

		// Property: Image source with auto-* strategy should produce a warning
		if sourceType == api.SourceTypeImage && IsAutoStrategy(strategy) {
			if result.Compatible {
				t.Fatalf("Image source with %s strategy should be incompatible", strategy)
			}
			if result.Warning == "" {
				t.Fatalf("Image source with %s strategy should produce a warning", strategy)
			}
		}

		// Property: Image source with dockerfile/nixpacks should produce a warning
		if sourceType == api.SourceTypeImage {
			if strategy == api.BuildStrategyDockerfile || strategy == api.BuildStrategyNixpacks {
				if result.Compatible {
					t.Fatalf("Image source with %s strategy should be incompatible", strategy)
				}
				if result.Warning == "" {
					t.Fatalf("Image source with %s strategy should produce a warning", strategy)
				}
			}
		}

		// Property: Git source with any strategy should be compatible (git is the most flexible)
		if sourceType == api.SourceTypeGit {
			if !result.Compatible {
				t.Fatalf("Git source with %s strategy should be compatible", strategy)
			}
		}

		// Property: Flake source with non-flake strategy should produce a warning
		if sourceType == api.SourceTypeFlake && strategy != api.BuildStrategyFlake {
			if result.Compatible {
				t.Fatalf("Flake source with %s strategy should be incompatible", strategy)
			}
			if result.Warning == "" {
				t.Fatalf("Flake source with %s strategy should produce a warning", strategy)
			}
		}
	})
}

// TestFormFieldStateDirtyTracking tests that dirty state is properly tracked.
func TestFormFieldStateDirtyTracking(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		fieldName := rapid.StringMatching(`[a-z][a-z_]{2,10}`).Draw(t, "fieldName")
		fieldLabel := rapid.StringMatching(`[A-Z][a-zA-Z ]{2,15}`).Draw(t, "fieldLabel")

		field := NewFormFieldState(fieldName, fieldLabel, false)

		// Property: New field should not be dirty
		if field.Dirty {
			t.Fatalf("New field should not be dirty")
		}

		// Set a value
		newValue := rapid.StringMatching(`[a-z]{1,10}`).Draw(t, "newValue")
		field.SetValue(newValue)

		// Property: Field should be dirty after setting value
		if !field.Dirty {
			t.Fatalf("Field should be dirty after SetValue()")
		}

		// Property: Value should be updated
		if field.Value != newValue {
			t.Fatalf("Field value should be updated. expected=%q, got=%q", newValue, field.Value)
		}
	})
}

// TestFormFieldStateTouchedTracking tests that touched state is properly tracked.
func TestFormFieldStateTouchedTracking(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		fieldName := rapid.StringMatching(`[a-z][a-z_]{2,10}`).Draw(t, "fieldName")
		fieldLabel := rapid.StringMatching(`[A-Z][a-zA-Z ]{2,15}`).Draw(t, "fieldLabel")

		field := NewFormFieldState(fieldName, fieldLabel, false)

		// Property: New field should not be touched
		if field.Touched {
			t.Fatalf("New field should not be touched")
		}

		// Focus the field
		field.SetFocused(true)

		// Property: Field should not be touched just from focusing
		if field.Touched {
			t.Fatalf("Field should not be touched just from focusing")
		}

		// Blur the field (lose focus)
		field.SetFocused(false)

		// Property: Field should be touched after losing focus
		if !field.Touched {
			t.Fatalf("Field should be touched after losing focus")
		}
	})
}
