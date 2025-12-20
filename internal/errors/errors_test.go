package errors

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// genErrorCode generates a random ErrorCode.
func genErrorCode(t *rapid.T) ErrorCode {
	codes := []ErrorCode{
		ErrUnknown,
		ErrConnection,
		ErrAuthentication,
		ErrNotFound,
		ErrValidation,
		ErrRateLimit,
		ErrConflict,
		ErrInternal,
	}
	return codes[rapid.IntRange(0, len(codes)-1).Draw(t, "error_code_idx")]
}

// genNonEmptyString generates a non-empty string for error messages.
func genNonEmptyString(t *rapid.T) string {
	return rapid.StringMatching(`[a-zA-Z0-9 _-]{1,50}`).Draw(t, "string")
}

// genCLIError generates a random CLIError.
func genCLIError(t *rapid.T) *CLIError {
	code := genErrorCode(t)
	message := genNonEmptyString(t)

	hasDetails := rapid.Bool().Draw(t, "has_details")
	hasHint := rapid.Bool().Draw(t, "has_hint")

	err := &CLIError{
		Code:    code,
		Message: message,
	}

	if hasDetails {
		err.Details = genNonEmptyString(t)
	}
	if hasHint {
		err.Hint = genNonEmptyString(t)
	}

	return err
}

// **Feature: narvana-cli-tui, Property 12: Error Exit Codes Are Non-Zero**
// **Validates: Requirements 6.3**
func TestErrorExitCodesAreNonZero(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random CLIError
		cliErr := genCLIError(t)

		// Get the exit code
		exitCode := cliErr.ExitCode()

		// Verify exit code is non-zero
		if exitCode == 0 {
			t.Errorf("exit code for error with code %v should be non-zero, got 0", cliErr.Code)
		}

		// Verify exit code is positive (standard convention)
		if exitCode < 0 {
			t.Errorf("exit code should be positive, got %d", exitCode)
		}
	})
}


// TestAllErrorCodesHaveNonZeroExitCode verifies that all defined error codes
// map to non-zero exit codes.
func TestAllErrorCodesHaveNonZeroExitCode(t *testing.T) {
	allCodes := []ErrorCode{
		ErrUnknown,
		ErrConnection,
		ErrAuthentication,
		ErrNotFound,
		ErrValidation,
		ErrRateLimit,
		ErrConflict,
		ErrInternal,
	}

	for _, code := range allCodes {
		err := &CLIError{Code: code, Message: "test"}
		exitCode := err.ExitCode()
		if exitCode == 0 {
			t.Errorf("error code %v has exit code 0, expected non-zero", code)
		}
	}
}

// TestGetExitCodeForNonCLIError verifies that non-CLIError errors return exit code 1.
func TestGetExitCodeForNonCLIError(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Create a regular error (not CLIError)
		errMsg := genNonEmptyString(t)
		regularErr := &simpleError{msg: errMsg}

		// Get exit code
		exitCode := GetExitCode(regularErr)

		// Should return 1 for non-CLIError
		if exitCode != 1 {
			t.Errorf("expected exit code 1 for non-CLIError, got %d", exitCode)
		}
	})
}

// simpleError is a simple error type for testing.
type simpleError struct {
	msg string
}

func (e *simpleError) Error() string {
	return e.msg
}

// TestGetExitCodeForNilError verifies that nil errors return exit code 0.
func TestGetExitCodeForNilError(t *testing.T) {
	exitCode := GetExitCode(nil)
	if exitCode != 0 {
		t.Errorf("expected exit code 0 for nil error, got %d", exitCode)
	}
}

// TestErrorCodeExitCodeMapping verifies the specific exit code mappings.
func TestErrorCodeExitCodeMapping(t *testing.T) {
	testCases := []struct {
		code         ErrorCode
		expectedExit int
	}{
		{ErrUnknown, 1},
		{ErrConnection, 2},
		{ErrAuthentication, 3},
		{ErrNotFound, 4},
		{ErrValidation, 5},
		{ErrRateLimit, 6},
		{ErrConflict, 7},
		{ErrInternal, 8},
	}

	for _, tc := range testCases {
		err := &CLIError{Code: tc.code, Message: "test"}
		exitCode := err.ExitCode()
		if exitCode != tc.expectedExit {
			t.Errorf("error code %v: expected exit code %d, got %d", tc.code, tc.expectedExit, exitCode)
		}
	}
}

// TestErrorFormatIncludesHint verifies that formatted errors include hints when present.
func TestErrorFormatIncludesHint(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		message := genNonEmptyString(t)
		hint := genNonEmptyString(t)

		err := &CLIError{
			Code:    genErrorCode(t),
			Message: message,
			Hint:    hint,
		}

		formatted := err.Format()

		// Verify message is present
		if !strings.Contains(formatted, message) {
			t.Errorf("formatted error should contain message %q", message)
		}

		// Verify hint is present
		if !strings.Contains(formatted, hint) {
			t.Errorf("formatted error should contain hint %q", hint)
		}

		// Verify "Hint:" label is present
		if !strings.Contains(formatted, "Hint:") {
			t.Error("formatted error should contain 'Hint:' label")
		}
	})
}

// TestErrorFormatIncludesDetails verifies that formatted errors include details when present.
func TestErrorFormatIncludesDetails(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		message := genNonEmptyString(t)
		details := genNonEmptyString(t)

		err := &CLIError{
			Code:    genErrorCode(t),
			Message: message,
			Details: details,
		}

		formatted := err.Format()

		// Verify message is present
		if !strings.Contains(formatted, message) {
			t.Errorf("formatted error should contain message %q", message)
		}

		// Verify details is present
		if !strings.Contains(formatted, details) {
			t.Errorf("formatted error should contain details %q", details)
		}

		// Verify "Details:" label is present
		if !strings.Contains(formatted, "Details:") {
			t.Error("formatted error should contain 'Details:' label")
		}
	})
}


// **Feature: narvana-cli-tui, Property 13: Not-Found Errors Contain Resource Identifier**
// **Validates: Requirements 7.3**
func TestNotFoundErrorsContainResourceIdentifier(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		// Generate random resource type and identifier
		resourceType := rapid.SampledFrom([]string{
			"application",
			"service",
			"deployment",
			"user",
			"team",
			"config",
		}).Draw(rt, "resource_type")

		identifier := rapid.StringMatching(`[a-z][a-z0-9-]{0,30}`).Draw(rt, "identifier")

		// Create not-found error
		err := NewNotFoundError(resourceType, identifier)

		// Verify the error message contains the resource type
		if !strings.Contains(err.Message, resourceType) {
			rt.Errorf("not-found error message should contain resource type %q, got: %s", resourceType, err.Message)
		}

		// Verify the error message contains the identifier
		if !strings.Contains(err.Message, identifier) {
			rt.Errorf("not-found error message should contain identifier %q, got: %s", identifier, err.Message)
		}

		// Verify the formatted output also contains both
		formatted := err.Format()
		if !strings.Contains(formatted, resourceType) {
			rt.Errorf("formatted not-found error should contain resource type %q, got: %s", resourceType, formatted)
		}
		if !strings.Contains(formatted, identifier) {
			rt.Errorf("formatted not-found error should contain identifier %q, got: %s", identifier, formatted)
		}

		// Verify the error code is ErrNotFound
		if err.Code != ErrNotFound {
			rt.Errorf("not-found error should have code ErrNotFound, got: %v", err.Code)
		}

		// Verify exit code is 4 (as per design)
		if err.ExitCode() != 4 {
			rt.Errorf("not-found error should have exit code 4, got: %d", err.ExitCode())
		}
	})
}

// TestNotFoundErrorWithSpecialCharacters verifies not-found errors handle special characters.
func TestNotFoundErrorWithSpecialCharacters(t *testing.T) {
	testCases := []struct {
		resourceType string
		identifier   string
	}{
		{"application", "my-app-123"},
		{"service", "web-server"},
		{"deployment", "v1.2.3"},
		{"config", "prod-config"},
	}

	for _, tc := range testCases {
		err := NewNotFoundError(tc.resourceType, tc.identifier)

		if !strings.Contains(err.Message, tc.resourceType) {
			t.Errorf("message should contain resource type %q", tc.resourceType)
		}
		if !strings.Contains(err.Message, tc.identifier) {
			t.Errorf("message should contain identifier %q", tc.identifier)
		}
	}
}

// TestNotFoundErrorFormat verifies the exact format of not-found errors.
func TestNotFoundErrorFormat(t *testing.T) {
	err := NewNotFoundError("application", "my-app")

	expectedMessage := "application 'my-app' not found"
	if err.Message != expectedMessage {
		t.Errorf("expected message %q, got %q", expectedMessage, err.Message)
	}

	// Verify hint is present
	if err.Hint == "" {
		t.Error("not-found error should have a hint")
	}
}
