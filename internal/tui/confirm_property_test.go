package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"pgregory.net/rapid"
)

// **Feature: tui-api-alignment, Property 18: Dirty State Confirmation**
// **Validates: Requirements 14.7**
// For any form with unsaved changes (dirty=true), pressing Esc SHALL display
// a confirmation dialog before exiting.
func TestDirtyStateConfirmation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate dirty state
		isDirty := rapid.Bool().Draw(t, "isDirty")

		// Check if confirmation should be shown
		shouldShow, dialog := HandleEscWithDirtyCheck(isDirty)

		// Property: If dirty, confirmation dialog should be shown
		if isDirty {
			if !shouldShow {
				t.Fatalf("HandleEscWithDirtyCheck should return true for dirty state")
			}
			if !dialog.IsVisible() {
				t.Fatalf("Dialog should be visible when dirty state is true")
			}
		}

		// Property: If not dirty, no confirmation dialog should be shown
		if !isDirty {
			if shouldShow {
				t.Fatalf("HandleEscWithDirtyCheck should return false for non-dirty state")
			}
		}
	})
}

// TestDirtyStateConfirmationDialogContent tests that the dirty state dialog has appropriate content.
func TestDirtyStateConfirmationDialogContent(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Create a dirty state confirmation dialog
		dialog := NewDirtyStateConfirmation()

		// Property: Dialog should have a title about unsaved changes
		if dialog.GetTitle() == "" {
			t.Fatalf("Dirty state dialog should have a title")
		}
		if !strings.Contains(strings.ToLower(dialog.GetTitle()), "unsaved") &&
			!strings.Contains(strings.ToLower(dialog.GetTitle()), "changes") {
			t.Fatalf("Dirty state dialog title should mention unsaved changes. got=%q", dialog.GetTitle())
		}

		// Property: Dialog should have a message
		if dialog.GetMessage() == "" {
			t.Fatalf("Dirty state dialog should have a message")
		}

		// Property: Dialog should have options
		options := dialog.GetOptions()
		if len(options) == 0 {
			t.Fatalf("Dirty state dialog should have options")
		}

		// Property: Dialog should have at least a cancel option
		hasCancel := false
		for _, opt := range options {
			if opt.Value == "cancel" || strings.Contains(strings.ToLower(opt.Label), "cancel") {
				hasCancel = true
				break
			}
		}
		if !hasCancel {
			t.Fatalf("Dirty state dialog should have a cancel option")
		}
	})
}

// TestConfirmationDialogNavigation tests keyboard navigation in the confirmation dialog.
func TestConfirmationDialogNavigation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Create a dialog with multiple options
		dialog := NewConfirmationDialog("Test", "Test message")
		dialog = dialog.Show()

		// Generate number of navigation steps
		numSteps := rapid.IntRange(0, 10).Draw(t, "numSteps")

		// Navigate down
		for i := 0; i < numSteps; i++ {
			dialog, _ = dialog.Update(tea.KeyMsg{Type: tea.KeyDown})
		}

		// Property: Selected index should be within bounds
		selected := dialog.GetSelected()
		if selected < 0 || selected >= len(dialog.GetOptions()) {
			t.Fatalf("Selected index should be within bounds. selected=%d, numOptions=%d",
				selected, len(dialog.GetOptions()))
		}

		// Navigate up
		for i := 0; i < numSteps; i++ {
			dialog, _ = dialog.Update(tea.KeyMsg{Type: tea.KeyUp})
		}

		// Property: Selected index should still be within bounds
		selected = dialog.GetSelected()
		if selected < 0 || selected >= len(dialog.GetOptions()) {
			t.Fatalf("Selected index should be within bounds after up navigation. selected=%d, numOptions=%d",
				selected, len(dialog.GetOptions()))
		}
	})
}

// TestConfirmationDialogEnterSelection tests that Enter key selects the current option.
func TestConfirmationDialogEnterSelection(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Create a dialog with custom options
		options := []ConfirmOption{
			{Label: "Option A", Value: "a"},
			{Label: "Option B", Value: "b"},
			{Label: "Option C", Value: "c"},
		}
		dialog := NewConfirmationDialog("Test", "Test message").WithOptions(options)
		dialog = dialog.Show()

		// Navigate to a random option
		targetIdx := rapid.IntRange(0, len(options)-1).Draw(t, "targetIdx")
		for i := 0; i < targetIdx; i++ {
			dialog, _ = dialog.Update(tea.KeyMsg{Type: tea.KeyDown})
		}

		// Press Enter
		var cmd tea.Cmd
		dialog, cmd = dialog.Update(tea.KeyMsg{Type: tea.KeyEnter})

		// Property: Dialog should no longer be visible after Enter
		if dialog.IsVisible() {
			t.Fatalf("Dialog should not be visible after Enter")
		}

		// Property: Result should match the selected option
		if dialog.GetResult() != options[targetIdx].Value {
			t.Fatalf("Result should match selected option. expected=%q, got=%q",
				options[targetIdx].Value, dialog.GetResult())
		}

		// Property: Command should return a ConfirmationResultMsg
		if cmd == nil {
			t.Fatalf("Enter should return a command")
		}
		msg := cmd()
		resultMsg, ok := msg.(ConfirmationResultMsg)
		if !ok {
			t.Fatalf("Command should return ConfirmationResultMsg, got %T", msg)
		}
		if resultMsg.Value != options[targetIdx].Value {
			t.Fatalf("ConfirmationResultMsg.Value should match selected option. expected=%q, got=%q",
				options[targetIdx].Value, resultMsg.Value)
		}
	})
}

// TestConfirmationDialogEscCancels tests that Esc key cancels the dialog.
func TestConfirmationDialogEscCancels(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate random title and message
		title := rapid.StringMatching(`[A-Za-z ]{5,20}`).Draw(t, "title")
		message := rapid.StringMatching(`[A-Za-z ]{10,50}`).Draw(t, "message")

		dialog := NewConfirmationDialog(title, message)
		dialog = dialog.Show()

		// Press Esc
		var cmd tea.Cmd
		dialog, cmd = dialog.Update(tea.KeyMsg{Type: tea.KeyEsc})

		// Property: Dialog should no longer be visible after Esc
		if dialog.IsVisible() {
			t.Fatalf("Dialog should not be visible after Esc")
		}

		// Property: Result should be "cancel"
		if dialog.GetResult() != "cancel" {
			t.Fatalf("Result should be 'cancel' after Esc. got=%q", dialog.GetResult())
		}

		// Property: Command should return a ConfirmationResultMsg with Confirmed=false
		if cmd == nil {
			t.Fatalf("Esc should return a command")
		}
		msg := cmd()
		resultMsg, ok := msg.(ConfirmationResultMsg)
		if !ok {
			t.Fatalf("Command should return ConfirmationResultMsg, got %T", msg)
		}
		if resultMsg.Confirmed {
			t.Fatalf("ConfirmationResultMsg.Confirmed should be false after Esc")
		}
	})
}

// TestConfirmationDialogViewRendering tests that the dialog view contains expected elements.
func TestConfirmationDialogViewRendering(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate title and message without special characters
		title := rapid.StringMatching(`[A-Za-z]{5,15}`).Draw(t, "title")
		message := rapid.StringMatching(`[A-Za-z]{10,30}`).Draw(t, "message")

		dialog := NewConfirmationDialog(title, message)
		dialog = dialog.Show()

		view := dialog.View()

		// Property: View should contain the title
		if !strings.Contains(view, title) {
			t.Fatalf("Dialog view should contain title %q, got:\n%s", title, view)
		}

		// Property: View should contain the message
		if !strings.Contains(view, message) {
			t.Fatalf("Dialog view should contain message %q, got:\n%s", message, view)
		}

		// Property: View should contain option labels
		for _, opt := range dialog.GetOptions() {
			if !strings.Contains(view, opt.Label) {
				t.Fatalf("Dialog view should contain option label %q, got:\n%s", opt.Label, view)
			}
		}
	})
}

// TestConfirmationDialogHiddenViewEmpty tests that hidden dialog returns empty view.
func TestConfirmationDialogHiddenViewEmpty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		title := rapid.StringMatching(`[A-Za-z]{5,15}`).Draw(t, "title")
		message := rapid.StringMatching(`[A-Za-z]{10,30}`).Draw(t, "message")

		dialog := NewConfirmationDialog(title, message)
		// Don't call Show() - dialog should be hidden by default

		view := dialog.View()

		// Property: Hidden dialog should return empty view
		if view != "" {
			t.Fatalf("Hidden dialog should return empty view, got:\n%s", view)
		}
	})
}

// TestShouldShowConfirmationFunction tests the ShouldShowConfirmation helper.
func TestShouldShowConfirmationFunction(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		isDirty := rapid.Bool().Draw(t, "isDirty")

		result := ShouldShowConfirmation(isDirty)

		// Property: ShouldShowConfirmation should return true iff dirty is true
		if result != isDirty {
			t.Fatalf("ShouldShowConfirmation(%v) should return %v, got %v", isDirty, isDirty, result)
		}
	})
}

// TestConfirmationDialogIgnoresInputWhenHidden tests that hidden dialog ignores input.
func TestConfirmationDialogIgnoresInputWhenHidden(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		dialog := NewConfirmationDialog("Test", "Test message")
		// Don't show the dialog

		initialSelected := dialog.GetSelected()

		// Try to navigate
		dialog, _ = dialog.Update(tea.KeyMsg{Type: tea.KeyDown})
		dialog, _ = dialog.Update(tea.KeyMsg{Type: tea.KeyUp})

		// Property: Selected should not change when dialog is hidden
		if dialog.GetSelected() != initialSelected {
			t.Fatalf("Hidden dialog should ignore navigation. initial=%d, current=%d",
				initialSelected, dialog.GetSelected())
		}

		// Try to press Enter
		dialog, cmd := dialog.Update(tea.KeyMsg{Type: tea.KeyEnter})

		// Property: No command should be returned when dialog is hidden
		if cmd != nil {
			t.Fatalf("Hidden dialog should not return command on Enter")
		}
	})
}
