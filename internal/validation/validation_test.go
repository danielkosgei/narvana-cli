package validation

import (
	"strings"
	"testing"
	"unicode"

	"pgregory.net/rapid"
)

// **Feature: narvana-cli-tui, Property 3: Application Name Validation**
// **Validates: Requirements 2.6**
//
// For any string containing characters outside the allowed set (lowercase
// alphanumeric and hyphens, starting with a letter), the name validator
// SHALL reject it and return an error describing the validation rules.
func TestAppNameValidation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random string that is invalid (contains disallowed characters
		// or doesn't start with a lowercase letter)
		invalidName := generateInvalidAppName(t)

		err := ValidateAppName(invalidName)

		// The validator must reject invalid names
		if err == nil {
			t.Fatalf("expected validation error for invalid name %q, got nil", invalidName)
		}

		// The error must be an AppNameValidationError
		if !IsAppNameValidationError(err) {
			t.Fatalf("expected AppNameValidationError, got %T", err)
		}

		// The error message must describe the validation rules
		errMsg := err.Error()
		if !strings.Contains(errMsg, "lowercase") || !strings.Contains(errMsg, "letter") {
			t.Fatalf("error message should describe validation rules, got: %s", errMsg)
		}
	})
}

// TestValidAppNamesAccepted verifies that valid application names are accepted.
func TestValidAppNamesAccepted(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		validName := generateValidAppName(t)

		err := ValidateAppName(validName)

		if err != nil {
			t.Fatalf("expected valid name %q to be accepted, got error: %v", validName, err)
		}
	})
}

// generateInvalidAppName generates strings that violate the app name rules.
func generateInvalidAppName(t *rapid.T) string {
	invalidType := rapid.IntRange(0, 4).Draw(t, "invalidType")

	switch invalidType {
	case 0:
		// Empty string
		return ""
	case 1:
		// Starts with a number
		digit := rapid.RuneFrom([]rune("0123456789")).Draw(t, "digit")
		rest := rapid.StringMatching(`[a-z0-9-]*`).Draw(t, "rest")
		return string(digit) + rest
	case 2:
		// Starts with a hyphen
		rest := rapid.StringMatching(`[a-z0-9-]*`).Draw(t, "rest")
		return "-" + rest
	case 3:
		// Contains uppercase letters
		prefix := rapid.StringMatching(`[a-z][a-z0-9-]*`).Draw(t, "prefix")
		upper := rapid.RuneFrom([]rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ")).Draw(t, "upper")
		suffix := rapid.StringMatching(`[a-z0-9-]*`).Draw(t, "suffix")
		return prefix + string(upper) + suffix
	case 4:
		// Contains special characters
		prefix := rapid.StringMatching(`[a-z][a-z0-9-]*`).Draw(t, "prefix")
		special := rapid.RuneFrom([]rune("!@#$%^&*()_+=[]{}|;':\",./<>?`~ ")).Draw(t, "special")
		suffix := rapid.StringMatching(`[a-z0-9-]*`).Draw(t, "suffix")
		return prefix + string(special) + suffix
	default:
		return ""
	}
}

// generateValidAppName generates strings that conform to the app name rules.
func generateValidAppName(t *rapid.T) string {
	// Must start with a lowercase letter
	firstChar := rapid.RuneFrom([]rune("abcdefghijklmnopqrstuvwxyz")).Draw(t, "firstChar")
	// Rest can be lowercase letters, numbers, or hyphens
	rest := rapid.StringMatching(`[a-z0-9-]{0,62}`).Draw(t, "rest")
	return string(firstChar) + rest
}

// TestAppNameValidationRulesDescription verifies that the rules description is informative.
func TestAppNameValidationRulesDescription(t *testing.T) {
	rules := AppNameRules()

	// Rules should mention key constraints
	if !strings.Contains(rules, "lowercase") {
		t.Error("rules should mention 'lowercase'")
	}
	if !strings.Contains(rules, "letter") {
		t.Error("rules should mention 'letter'")
	}
	if !strings.Contains(rules, "hyphen") {
		t.Error("rules should mention 'hyphen'")
	}
}

// TestSpecificInvalidNames tests specific invalid name patterns as examples.
func TestSpecificInvalidNames(t *testing.T) {
	invalidNames := []struct {
		name   string
		reason string
	}{
		{"", "empty string"},
		{"123app", "starts with number"},
		{"-myapp", "starts with hyphen"},
		{"MyApp", "contains uppercase"},
		{"my_app", "contains underscore"},
		{"my app", "contains space"},
		{"my.app", "contains dot"},
	}

	for _, tc := range invalidNames {
		t.Run(tc.reason, func(t *testing.T) {
			err := ValidateAppName(tc.name)
			if err == nil {
				t.Errorf("expected error for %q (%s), got nil", tc.name, tc.reason)
			}
		})
	}
}

// TestSpecificValidNames tests specific valid name patterns as examples.
func TestSpecificValidNames(t *testing.T) {
	validNames := []string{
		"a",
		"myapp",
		"my-app",
		"app123",
		"a1b2c3",
		"my-app-v2",
	}

	for _, name := range validNames {
		t.Run(name, func(t *testing.T) {
			err := ValidateAppName(name)
			if err != nil {
				t.Errorf("expected %q to be valid, got error: %v", name, err)
			}
		})
	}
}

// isValidAppNameChar checks if a character is valid in an app name (after first char).
func isValidAppNameChar(r rune) bool {
	return unicode.IsLower(r) || unicode.IsDigit(r) || r == '-'
}
