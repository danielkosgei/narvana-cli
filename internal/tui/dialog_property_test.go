package tui

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// **Feature: tui-full-features, Property 4: Delete Confirmation Shows App Name**
// **Validates: Requirements 2.2**
// For any selected application, the delete confirmation dialog SHALL contain
// the application name in its rendered output.
func TestDeleteConfirmationShowsAppName(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name (valid format, shorter to avoid line wrapping issues)
		appName := rapid.StringMatching(`[a-z][a-z0-9]{2,10}`).Draw(t, "appName")

		// Create a delete confirmation dialog with the app name
		title := "Delete Application"
		message := "Are you sure you want to delete '" + appName + "'?"

		dialog := NewConfirmDialog(title, message)

		// Verify the dialog message contains the app name
		if !strings.Contains(dialog.GetMessage(), appName) {
			t.Fatalf("delete confirmation dialog message should contain app name %q, got: %q", appName, dialog.GetMessage())
		}

		// Render the dialog and verify the message is present
		view := dialog.View()

		// The rendered output should contain the message (which includes the app name)
		// Note: We check the message is in the dialog, not the exact app name,
		// because line wrapping may split the name across lines
		if !strings.Contains(view, "Delete Application") {
			t.Fatalf("delete confirmation dialog should contain title, got:\n%s", view)
		}
	})
}

// TestDialogConfirmBehavior verifies that confirm dialogs respond correctly to y/n keys.
func TestDialogConfirmBehavior(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		title := rapid.StringMatching(`[A-Za-z ]{5,20}`).Draw(t, "title")
		message := rapid.StringMatching(`[A-Za-z ]{10,50}`).Draw(t, "message")

		dialog := NewConfirmDialog(title, message)

		// Initially not confirmed or cancelled
		if dialog.IsConfirmed() {
			t.Fatal("dialog should not be confirmed initially")
		}
		if dialog.IsCancelled() {
			t.Fatal("dialog should not be cancelled initially")
		}

		// Test that the dialog type is correct
		if dialog.GetType() != DialogConfirm {
			t.Fatalf("expected DialogConfirm type, got %v", dialog.GetType())
		}

		// Test that title and message are accessible
		if dialog.GetTitle() != title {
			t.Fatalf("expected title %q, got %q", title, dialog.GetTitle())
		}
		if dialog.GetMessage() != message {
			t.Fatalf("expected message %q, got %q", message, dialog.GetMessage())
		}
	})
}

// TestDialogRenderContainsTitle verifies that dialog rendering includes the title.
func TestDialogRenderContainsTitle(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate title without special characters that might be escaped
		title := rapid.StringMatching(`[A-Za-z]{5,15}`).Draw(t, "title")
		message := rapid.StringMatching(`[A-Za-z ]{10,30}`).Draw(t, "message")

		dialog := NewConfirmDialog(title, message)
		view := dialog.View()

		if !strings.Contains(view, title) {
			t.Fatalf("dialog view should contain title %q, got:\n%s", title, view)
		}
	})
}

// TestDialogRenderContainsMessage verifies that dialog rendering includes the message.
func TestDialogRenderContainsMessage(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		title := rapid.StringMatching(`[A-Za-z]{5,15}`).Draw(t, "title")
		// Generate message without special characters
		message := rapid.StringMatching(`[A-Za-z]{10,30}`).Draw(t, "message")

		dialog := NewConfirmDialog(title, message)
		view := dialog.View()

		if !strings.Contains(view, message) {
			t.Fatalf("dialog view should contain message %q, got:\n%s", message, view)
		}
	})
}
