package tui

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// **Feature: tui-full-features, Property 2: Form Validation Rejects Invalid Names**
// **Validates: Requirements 1.4**
// For any application name that does not match the valid pattern (lowercase alphanumeric
// and hyphens, starting with letter), the form validation SHALL return an error and prevent submission.
func TestFormValidationRejectsInvalidNames(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate invalid app names using various strategies
		invalidNameType := rapid.IntRange(0, 5).Draw(t, "invalidNameType")

		var invalidName string
		switch invalidNameType {
		case 0:
			// Name starting with a number
			invalidName = rapid.StringMatching(`[0-9][a-z0-9-]{1,10}`).Draw(t, "startsWithNumber")
		case 1:
			// Name starting with a hyphen
			invalidName = "-" + rapid.StringMatching(`[a-z0-9-]{1,10}`).Draw(t, "startsWithHyphen")
		case 2:
			// Name with uppercase letters - generate a name with at least one uppercase
			prefix := rapid.StringMatching(`[a-z][a-z0-9]{0,4}`).Draw(t, "prefix")
			upperChar := rapid.StringMatching(`[A-Z]`).Draw(t, "upperChar")
			suffix := rapid.StringMatching(`[a-z0-9]{0,4}`).Draw(t, "suffix")
			invalidName = prefix + upperChar + suffix
		case 3:
			// Name with consecutive hyphens
			invalidName = rapid.StringMatching(`[a-z][a-z0-9]*--[a-z0-9]+`).Draw(t, "consecutiveHyphens")
		case 4:
			// Name ending with a hyphen
			invalidName = rapid.StringMatching(`[a-z][a-z0-9-]{0,8}-`).Draw(t, "endsWithHyphen")
		case 5:
			// Name that is too short (single character)
			invalidName = rapid.StringMatching(`[a-z]`).Draw(t, "tooShort")
		}

		// Validate the name
		err := ValidateAppName(invalidName)

		// The validation should return an error for invalid names
		if err == nil {
			t.Fatalf("ValidateAppName(%q) should return an error for invalid name, but got nil", invalidName)
		}
	})
}

// TestFormValidationAcceptsValidNames verifies that valid names are accepted.
func TestFormValidationAcceptsValidNames(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate valid app names: lowercase alphanumeric with hyphens, starting with letter
		// Pattern: starts with letter, middle can have letters/numbers/single-hyphens, ends with letter/number
		// Length: 2-63 characters
		
		// Generate a valid name manually to ensure no consecutive hyphens
		length := rapid.IntRange(2, 20).Draw(t, "length")
		
		var sb strings.Builder
		// First character must be a letter
		firstChar := rapid.StringMatching(`[a-z]`).Draw(t, "firstChar")
		sb.WriteString(firstChar)
		
		// Middle characters (if any)
		for i := 1; i < length-1; i++ {
			// Avoid consecutive hyphens
			prevChar := sb.String()[sb.Len()-1]
			if prevChar == '-' {
				// Must be alphanumeric
				char := rapid.StringMatching(`[a-z0-9]`).Draw(t, "middleCharAfterHyphen")
				sb.WriteString(char)
			} else {
				// Can be alphanumeric or hyphen
				char := rapid.StringMatching(`[a-z0-9-]`).Draw(t, "middleChar")
				sb.WriteString(char)
			}
		}
		
		// Last character must be alphanumeric (if length > 1)
		if length > 1 {
			lastChar := rapid.StringMatching(`[a-z0-9]`).Draw(t, "lastChar")
			sb.WriteString(lastChar)
		}
		
		validName := sb.String()
		
		// Validate the name
		err := ValidateAppName(validName)

		// The validation should accept valid names
		if err != nil {
			t.Fatalf("ValidateAppName(%q) should accept valid name, but got error: %v", validName, err)
		}
	})
}
