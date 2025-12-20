package tui

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// **Feature: tui-full-features, Property 13: Success Toast on API Success**
// **Validates: Requirements 8.1**
// For any API operation that completes successfully, the model SHALL display a success toast.
func TestSuccessToastOnAPISuccess(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random success message
		message := rapid.StringMatching(`[A-Za-z ]{5,30}`).Draw(t, "message")

		// Create a success toast
		toast := NewSuccessToast(message)

		// Verify the toast is of success type
		if toast.GetType() != ToastSuccess {
			t.Fatalf("expected ToastSuccess type, got %v", toast.GetType())
		}

		// Verify the toast is visible
		if !toast.IsVisible() {
			t.Fatal("success toast should be visible initially")
		}

		// Verify the toast message contains the original message
		if !strings.Contains(toast.GetMessage(), message) {
			t.Fatalf("toast message should contain %q, got %q", message, toast.GetMessage())
		}

		// Verify the rendered view contains the message
		view := toast.View()
		if !strings.Contains(view, message) {
			t.Fatalf("toast view should contain message %q, got:\n%s", message, view)
		}
	})
}

// **Feature: tui-full-features, Property 14: Error Toast Contains Reason**
// **Validates: Requirements 8.2**
// For any API operation that fails with an error message, the error toast SHALL contain the failure reason.
func TestErrorToastContainsReason(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random error reason
		reason := rapid.StringMatching(`[A-Za-z ]{5,30}`).Draw(t, "reason")

		// Create an error toast with the reason
		toast := NewErrorToast(reason)

		// Verify the toast is of error type
		if toast.GetType() != ToastError {
			t.Fatalf("expected ToastError type, got %v", toast.GetType())
		}

		// Verify the toast is visible
		if !toast.IsVisible() {
			t.Fatal("error toast should be visible initially")
		}

		// Verify the toast message contains the error reason
		if !strings.Contains(toast.GetMessage(), reason) {
			t.Fatalf("error toast message should contain reason %q, got %q", reason, toast.GetMessage())
		}

		// Verify the rendered view contains the reason
		view := toast.View()
		if !strings.Contains(view, reason) {
			t.Fatalf("error toast view should contain reason %q, got:\n%s", reason, view)
		}
	})
}

// TestToastDismissal verifies that toasts become invisible after dismissal.
func TestToastDismissal(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		message := rapid.StringMatching(`[A-Za-z ]{5,20}`).Draw(t, "message")

		// Create a toast
		toast := NewSuccessToast(message)

		// Initially visible
		if !toast.IsVisible() {
			t.Fatal("toast should be visible initially")
		}

		// Simulate dismissal
		toast, _ = toast.Update(ToastDismissedMsg{})

		// Should be invisible after dismissal
		if toast.IsVisible() {
			t.Fatal("toast should not be visible after dismissal")
		}

		// View should be empty when not visible
		view := toast.View()
		if view != "" {
			t.Fatalf("toast view should be empty when not visible, got: %q", view)
		}
	})
}

// TestInfoToastCreation verifies info toast creation.
func TestInfoToastCreation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		message := rapid.StringMatching(`[A-Za-z ]{5,20}`).Draw(t, "message")

		toast := NewInfoToast(message)

		if toast.GetType() != ToastInfo {
			t.Fatalf("expected ToastInfo type, got %v", toast.GetType())
		}

		if !strings.Contains(toast.GetMessage(), message) {
			t.Fatalf("info toast message should contain %q, got %q", message, toast.GetMessage())
		}
	})
}
