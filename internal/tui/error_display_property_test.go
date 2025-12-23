package tui

import (
	"net/http"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"pgregory.net/rapid"

	"github.com/narvanalabs/narvana-cli/internal/api"
)

// **Feature: tui-api-alignment, Property 15: Error Retry Availability**
// **Validates: Requirements 15.2**
// For any API error with status code 5xx, the TUI SHALL offer a retry option.
func TestErrorRetryAvailability(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate an HTTP status code
		statusCode := rapid.IntRange(100, 599).Draw(t, "statusCode")

		// Check if the status code should be retryable
		isRetryable := IsRetryableHTTPStatus(statusCode)

		// Property: 5xx status codes (500-599) should be retryable
		is5xx := statusCode >= http.StatusInternalServerError && statusCode < 600
		if is5xx != isRetryable {
			t.Fatalf("IsRetryableHTTPStatus(%d) should return %v for 5xx status, got %v",
				statusCode, is5xx, isRetryable)
		}
	})
}

// TestErrorRetryAvailabilityWithCLIError tests retry availability with CLIError.
func TestErrorRetryAvailabilityWithCLIError(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate an error code
		errorCodes := []api.ErrorCode{
			api.ErrUnknown,
			api.ErrConnection,
			api.ErrAuthentication,
			api.ErrNotFound,
			api.ErrValidation,
			api.ErrRateLimit,
			api.ErrConflict,
			api.ErrInternal,
		}
		codeIdx := rapid.IntRange(0, len(errorCodes)-1).Draw(t, "codeIdx")
		errorCode := errorCodes[codeIdx]

		// Create a CLIError with the generated code
		cliErr := &api.CLIError{
			Code:    errorCode,
			Message: "Test error message",
			Details: "Test details",
		}

		// Check if the error should be retryable
		isRetryable := IsRetryableError(cliErr)

		// Property: Only ErrInternal (5xx equivalent) should be retryable
		shouldBeRetryable := errorCode == api.ErrInternal
		if shouldBeRetryable != isRetryable {
			t.Fatalf("IsRetryableError with code %v should return %v, got %v",
				errorCode, shouldBeRetryable, isRetryable)
		}
	})
}

// TestErrorDisplayRetryAction tests that retryable errors have retry action.
func TestErrorDisplayRetryAction(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate an error code
		errorCodes := []api.ErrorCode{
			api.ErrUnknown,
			api.ErrConnection,
			api.ErrAuthentication,
			api.ErrNotFound,
			api.ErrValidation,
			api.ErrRateLimit,
			api.ErrConflict,
			api.ErrInternal,
		}
		codeIdx := rapid.IntRange(0, len(errorCodes)-1).Draw(t, "codeIdx")
		errorCode := errorCodes[codeIdx]

		// Create a CLIError
		cliErr := &api.CLIError{
			Code:    errorCode,
			Message: "Test error",
		}

		// Create error display
		display := NewErrorDisplay(cliErr)

		// Property: If error is retryable, display should have retry action
		if errorCode == api.ErrInternal {
			if !display.CanRetry() {
				t.Fatalf("ErrorDisplay for ErrInternal should have CanRetry() = true")
			}

			// Check that retry action exists
			hasRetryAction := false
			for _, action := range display.GetActions() {
				if action.Value == "retry" {
					hasRetryAction = true
					break
				}
			}
			if !hasRetryAction {
				t.Fatalf("ErrorDisplay for ErrInternal should have retry action")
			}
		}
	})
}

// TestErrorDisplaySetRetryable tests the SetRetryable method.
func TestErrorDisplaySetRetryable(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate retryable state
		canRetry := rapid.Bool().Draw(t, "canRetry")

		// Create a basic error display
		display := NewErrorDisplay(&api.CLIError{
			Code:    api.ErrValidation, // Non-retryable by default
			Message: "Test error",
		})

		// Set retryable state
		display = display.SetRetryable(canRetry)

		// Property: CanRetry should match what was set
		if display.CanRetry() != canRetry {
			t.Fatalf("CanRetry() should return %v after SetRetryable(%v)", canRetry, canRetry)
		}

		// Property: If retryable, should have retry action
		if canRetry {
			hasRetryAction := false
			for _, action := range display.GetActions() {
				if action.Value == "retry" {
					hasRetryAction = true
					break
				}
			}
			if !hasRetryAction {
				t.Fatalf("ErrorDisplay with CanRetry=true should have retry action")
			}
		}
	})
}

// TestErrorDisplayOCIFallback tests OCI fallback functionality.
func TestErrorDisplayOCIFallback(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate OCI fallback state
		ociFallback := rapid.Bool().Draw(t, "ociFallback")
		message := rapid.StringMatching(`[A-Za-z ]{10,30}`).Draw(t, "message")

		// Create error display
		display := NewErrorDisplay(&api.CLIError{
			Code:    api.ErrInternal,
			Message: "Build failed",
		})

		// Set OCI fallback
		display = display.SetOCIFallback(ociFallback, message)

		// Property: HasOCIFallback should match what was set
		if display.HasOCIFallback() != ociFallback {
			t.Fatalf("HasOCIFallback() should return %v after SetOCIFallback(%v, ...)",
				ociFallback, ociFallback)
		}

		// Property: If OCI fallback enabled, should have retry_oci action
		if ociFallback {
			hasOCIAction := false
			for _, action := range display.GetActions() {
				if action.Value == "retry_oci" {
					hasOCIAction = true
					break
				}
			}
			if !hasOCIAction {
				t.Fatalf("ErrorDisplay with OCI fallback should have retry_oci action")
			}
		}

		// Property: OCI fallback message should be stored
		if ociFallback && display.GetOCIFallbackMessage() != message {
			t.Fatalf("GetOCIFallbackMessage() should return %q, got %q",
				message, display.GetOCIFallbackMessage())
		}
	})
}

// TestErrorDisplaySuggestions tests adding suggestions.
func TestErrorDisplaySuggestions(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate suggestions
		numSuggestions := rapid.IntRange(0, 5).Draw(t, "numSuggestions")
		suggestions := make([]string, numSuggestions)
		for i := 0; i < numSuggestions; i++ {
			suggestions[i] = rapid.StringMatching(`[A-Za-z ]{5,20}`).Draw(t, "suggestion")
		}

		// Create error display
		display := NewErrorDisplay(&api.CLIError{
			Code:    api.ErrValidation,
			Message: "Test error",
		})

		// Add suggestions
		for _, s := range suggestions {
			display = display.AddSuggestion(s)
		}

		// Property: All suggestions should be present
		displaySuggestions := display.GetSuggestions()
		for _, s := range suggestions {
			found := false
			for _, ds := range displaySuggestions {
				if ds == s {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("Suggestion %q should be in display suggestions", s)
			}
		}
	})
}

// TestErrorDisplayViewContainsSuggestions tests that view contains suggestions.
func TestErrorDisplayViewContainsSuggestions(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a suggestion
		suggestion := rapid.StringMatching(`[A-Za-z]{5,15}`).Draw(t, "suggestion")

		// Create error display with suggestion
		display := NewErrorDisplay(&api.CLIError{
			Code:    api.ErrValidation,
			Message: "Test error",
		})
		display = display.AddSuggestion(suggestion)

		view := display.View()

		// Property: View should contain the suggestion
		if !strings.Contains(view, suggestion) {
			t.Fatalf("View should contain suggestion %q, got:\n%s", suggestion, view)
		}
	})
}

// TestErrorDisplayKeyboardNavigation tests keyboard navigation.
func TestErrorDisplayKeyboardNavigation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Create error display with retry enabled (to have multiple actions)
		display := NewErrorDisplay(&api.CLIError{
			Code:    api.ErrInternal,
			Message: "Test error",
		})
		display = display.SetRetryable(true)
		display = display.SetOCIFallback(true, "OCI fallback available")

		numActions := len(display.GetActions())
		if numActions == 0 {
			t.Skip("No actions to navigate")
		}

		// Generate navigation steps
		numSteps := rapid.IntRange(0, 10).Draw(t, "numSteps")

		// Navigate down
		for i := 0; i < numSteps; i++ {
			display, _ = display.Update(tea.KeyMsg{Type: tea.KeyDown})
		}

		// Property: Selected action should be within bounds
		selected := display.GetSelectedAction()
		if selected < 0 || selected >= numActions {
			t.Fatalf("Selected action should be within bounds. selected=%d, numActions=%d",
				selected, numActions)
		}

		// Navigate up
		for i := 0; i < numSteps; i++ {
			display, _ = display.Update(tea.KeyMsg{Type: tea.KeyUp})
		}

		// Property: Selected action should still be within bounds
		selected = display.GetSelectedAction()
		if selected < 0 || selected >= numActions {
			t.Fatalf("Selected action should be within bounds after up navigation. selected=%d, numActions=%d",
				selected, numActions)
		}
	})
}

// TestErrorDisplayRetryKeyShortcut tests the R key shortcut for retry.
func TestErrorDisplayRetryKeyShortcut(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate retryable state
		canRetry := rapid.Bool().Draw(t, "canRetry")

		// Create error display
		display := NewErrorDisplay(&api.CLIError{
			Code:    api.ErrValidation,
			Message: "Test error",
		})
		display = display.SetRetryable(canRetry)

		// Press R key
		var cmd tea.Cmd
		display, cmd = display.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})

		// Property: If retryable, R should trigger retry action
		if canRetry {
			if cmd == nil {
				t.Fatalf("R key should return command when retryable")
			}
			msg := cmd()
			actionMsg, ok := msg.(ErrorActionMsg)
			if !ok {
				t.Fatalf("R key should return ErrorActionMsg, got %T", msg)
			}
			if actionMsg.Action != "retry" {
				t.Fatalf("R key should return retry action, got %q", actionMsg.Action)
			}
		} else {
			// If not retryable, R should not trigger anything
			if cmd != nil {
				t.Fatalf("R key should not return command when not retryable")
			}
		}
	})
}

// TestErrorDisplayOCIKeyShortcut tests the O key shortcut for OCI retry.
func TestErrorDisplayOCIKeyShortcut(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate OCI fallback state
		ociFallback := rapid.Bool().Draw(t, "ociFallback")

		// Create error display
		display := NewErrorDisplay(&api.CLIError{
			Code:    api.ErrInternal,
			Message: "Build failed",
		})
		display = display.SetOCIFallback(ociFallback, "OCI fallback available")

		// Press O key
		var cmd tea.Cmd
		display, cmd = display.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})

		// Property: If OCI fallback enabled, O should trigger retry_oci action
		if ociFallback {
			if cmd == nil {
				t.Fatalf("O key should return command when OCI fallback enabled")
			}
			msg := cmd()
			actionMsg, ok := msg.(ErrorActionMsg)
			if !ok {
				t.Fatalf("O key should return ErrorActionMsg, got %T", msg)
			}
			if actionMsg.Action != "retry_oci" {
				t.Fatalf("O key should return retry_oci action, got %q", actionMsg.Action)
			}
		} else {
			// If OCI fallback not enabled, O should not trigger anything
			if cmd != nil {
				t.Fatalf("O key should not return command when OCI fallback not enabled")
			}
		}
	})
}

// TestErrorDisplayEscDismisses tests that Esc key dismisses the error display.
func TestErrorDisplayEscDismisses(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Create error display
		display := NewErrorDisplay(&api.CLIError{
			Code:    api.ErrValidation,
			Message: "Test error",
		})

		// Press Esc
		var cmd tea.Cmd
		display, cmd = display.Update(tea.KeyMsg{Type: tea.KeyEsc})

		// Property: Display should no longer be visible
		if display.IsVisible() {
			t.Fatalf("Display should not be visible after Esc")
		}

		// Property: Command should return dismiss action
		if cmd == nil {
			t.Fatalf("Esc should return a command")
		}
		msg := cmd()
		actionMsg, ok := msg.(ErrorActionMsg)
		if !ok {
			t.Fatalf("Esc should return ErrorActionMsg, got %T", msg)
		}
		if actionMsg.Action != "dismiss" {
			t.Fatalf("Esc should return dismiss action, got %q", actionMsg.Action)
		}
	})
}

// TestErrorDisplayHiddenIgnoresInput tests that hidden display ignores input.
func TestErrorDisplayHiddenIgnoresInput(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Create error display and hide it
		display := NewErrorDisplay(&api.CLIError{
			Code:    api.ErrInternal,
			Message: "Test error",
		})
		display = display.SetRetryable(true)
		display = display.Hide()

		initialSelected := display.GetSelectedAction()

		// Try to navigate
		display, _ = display.Update(tea.KeyMsg{Type: tea.KeyDown})
		display, _ = display.Update(tea.KeyMsg{Type: tea.KeyUp})

		// Property: Selected should not change when display is hidden
		if display.GetSelectedAction() != initialSelected {
			t.Fatalf("Hidden display should ignore navigation. initial=%d, current=%d",
				initialSelected, display.GetSelectedAction())
		}

		// Try to press R
		display, cmd := display.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})

		// Property: No command should be returned when display is hidden
		if cmd != nil {
			t.Fatalf("Hidden display should not return command on R key")
		}
	})
}

// TestErrorDisplayViewEmpty tests that hidden display returns empty view.
func TestErrorDisplayViewEmpty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Create error display and hide it
		display := NewErrorDisplay(&api.CLIError{
			Code:    api.ErrValidation,
			Message: "Test error",
		})
		display = display.Hide()

		view := display.View()

		// Property: Hidden display should return empty view
		if view != "" {
			t.Fatalf("Hidden display should return empty view, got:\n%s", view)
		}
	})
}

// TestHandleAPIErrorReturnsCorrectType tests HandleAPIError helper.
func TestHandleAPIErrorReturnsCorrectType(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate an error code
		errorCodes := []api.ErrorCode{
			api.ErrUnknown,
			api.ErrConnection,
			api.ErrAuthentication,
			api.ErrNotFound,
			api.ErrValidation,
			api.ErrRateLimit,
			api.ErrConflict,
			api.ErrInternal,
		}
		codeIdx := rapid.IntRange(0, len(errorCodes)-1).Draw(t, "codeIdx")
		errorCode := errorCodes[codeIdx]

		// Create a CLIError
		cliErr := &api.CLIError{
			Code:    errorCode,
			Message: "Test error",
		}

		// Handle the error
		display := HandleAPIError(cliErr)

		// Property: Display should be visible
		if !display.IsVisible() {
			t.Fatalf("HandleAPIError should return visible display")
		}

		// Property: Internal errors should be retryable
		if errorCode == api.ErrInternal && !display.CanRetry() {
			t.Fatalf("HandleAPIError for ErrInternal should return retryable display")
		}

		// Property: Connection errors should be retryable (network errors)
		if errorCode == api.ErrConnection && !display.CanRetry() {
			t.Fatalf("HandleAPIError for ErrConnection should return retryable display")
		}
	})
}

// TestNilErrorHandling tests handling of nil errors.
func TestNilErrorHandling(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Test IsRetryableError with nil
		if IsRetryableError(nil) {
			t.Fatalf("IsRetryableError(nil) should return false")
		}

		// Test HandleAPIError with nil
		display := HandleAPIError(nil)
		if display.IsVisible() {
			t.Fatalf("HandleAPIError(nil) should return non-visible display")
		}
	})
}

// TestBuildErrorDisplaySuggestions tests build error display has appropriate suggestions.
func TestBuildErrorDisplaySuggestions(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate error message type
		errorTypes := []string{
			"vendor hash mismatch",
			"flake.nix not found",
			"build timeout exceeded",
			"generic error",
		}
		typeIdx := rapid.IntRange(0, len(errorTypes)-1).Draw(t, "typeIdx")
		errorMsg := errorTypes[typeIdx]

		// Create build error display
		display := NewBuildErrorDisplay(&api.CLIError{
			Code:    api.ErrInternal,
			Message: errorMsg,
		}, "auto-go")

		// Property: Build error display should have suggestions
		suggestions := display.GetSuggestions()
		if len(suggestions) == 0 {
			t.Fatalf("Build error display should have suggestions")
		}

		// Property: Hash-related errors should suggest OCI fallback
		if strings.Contains(errorMsg, "hash") {
			if !display.HasOCIFallback() {
				t.Fatalf("Hash-related build errors should have OCI fallback option")
			}
		}
	})
}
