package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"pgregory.net/rapid"
)

// **Feature: tui-full-features, Property 3: Escape Cancels Forms**
// **Validates: Requirements 1.5, 2.4, 9.4**
// For any form or dialog overlay, pressing Escape SHALL close the overlay
// and return to the previous view state.
func TestEscapeCancelsForms(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random overlay type that uses forms or dialogs
		overlayTypes := []OverlayState{
			OverlayCreateApp,
			OverlayDeleteApp,
			OverlayDeploy,
			OverlayScale,
			OverlayRestartConfirm,
			OverlayAddSecret,
			OverlayDeleteSecret,
			OverlayHelp,
		}

		overlayIdx := rapid.IntRange(0, len(overlayTypes)-1).Draw(t, "overlayIdx")
		overlay := overlayTypes[overlayIdx]

		// Create a model with the overlay active
		model := NewModel(nil)
		model.overlay = overlay

		// Set up the appropriate component based on overlay type
		switch overlay {
		case OverlayCreateApp, OverlayDeploy, OverlayAddSecret:
			model.form = NewFormModel("Test Form", []FormField{
				{Label: "Test", Placeholder: "test", Required: true},
			})
		case OverlayDeleteApp, OverlayRestartConfirm, OverlayDeleteSecret:
			model.dialog = NewConfirmDialog("Test", "Test message")
		case OverlayScale:
			model.selectList = NewSelectModel("Test", []SelectOption{
				{Label: "Option 1", Value: "1"},
			})
		case OverlayHelp:
			// Help overlay doesn't need additional setup
		}

		// Verify overlay is active before escape
		if model.GetOverlay() == OverlayNone {
			t.Fatal("overlay should be active before escape")
		}

		// Send escape key
		escMsg := tea.KeyMsg{Type: tea.KeyEscape}
		newModel, _ := model.Update(escMsg)
		updatedModel := newModel.(Model)

		// Verify overlay is closed after escape
		if updatedModel.GetOverlay() != OverlayNone {
			t.Fatalf("overlay should be OverlayNone after escape, got %v", updatedModel.GetOverlay())
		}
	})
}

// TestEscapeDoesNotAffectDashboard verifies that escape on dashboard without overlay does nothing.
func TestEscapeDoesNotAffectDashboard(t *testing.T) {
	model := NewModel(nil)
	model.viewState = ViewDashboard
	model.overlay = OverlayNone

	// Send escape key
	escMsg := tea.KeyMsg{Type: tea.KeyEscape}
	newModel, _ := model.Update(escMsg)
	updatedModel := newModel.(Model)

	// Should still be on dashboard
	if updatedModel.GetViewState() != ViewDashboard {
		t.Fatalf("should still be on dashboard, got %v", updatedModel.GetViewState())
	}
}

// TestEscapeGoesBackFromNonDashboardViews verifies escape navigates back from other views.
func TestEscapeGoesBackFromNonDashboardViews(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a non-dashboard view
		views := []ViewState{ViewAppDetail, ViewLogs}
		viewIdx := rapid.IntRange(0, len(views)-1).Draw(t, "viewIdx")
		view := views[viewIdx]

		model := NewModel(nil)
		model.viewState = view
		model.overlay = OverlayNone
		model.viewHistory = []ViewState{ViewDashboard}

		// Send escape key
		escMsg := tea.KeyMsg{Type: tea.KeyEscape}
		newModel, _ := model.Update(escMsg)
		updatedModel := newModel.(Model)

		// Should go back to dashboard
		if updatedModel.GetViewState() != ViewDashboard {
			t.Fatalf("should go back to dashboard from %v, got %v", view, updatedModel.GetViewState())
		}
	})
}


// **Feature: tui-full-features, Property 16: Help Overlay Keyboard Trigger**
// **Validates: Requirements 9.2**
// For any view state, pressing '?' SHALL display the help overlay.
func TestHelpOverlayKeyboardTrigger(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random view state
		views := []ViewState{ViewDashboard, ViewAppDetail, ViewLogs}
		viewIdx := rapid.IntRange(0, len(views)-1).Draw(t, "viewIdx")
		view := views[viewIdx]

		// Create a model in the given view state with no overlay
		model := NewModel(nil)
		model.viewState = view
		model.overlay = OverlayNone

		// Verify no overlay is active
		if model.GetOverlay() != OverlayNone {
			t.Fatal("overlay should be OverlayNone initially")
		}

		// Send '?' key
		helpMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}}
		newModel, _ := model.Update(helpMsg)
		updatedModel := newModel.(Model)

		// Verify help overlay is now active
		if updatedModel.GetOverlay() != OverlayHelp {
			t.Fatalf("overlay should be OverlayHelp after pressing '?', got %v", updatedModel.GetOverlay())
		}
	})
}

// TestHelpOverlayToggle verifies that pressing '?' again closes the help overlay.
func TestHelpOverlayToggle(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random view state
		views := []ViewState{ViewDashboard, ViewAppDetail, ViewLogs}
		viewIdx := rapid.IntRange(0, len(views)-1).Draw(t, "viewIdx")
		view := views[viewIdx]

		// Create a model with help overlay active
		model := NewModel(nil)
		model.viewState = view
		model.overlay = OverlayHelp

		// Send '?' key to toggle off
		helpMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}}
		newModel, _ := model.Update(helpMsg)
		updatedModel := newModel.(Model)

		// Verify help overlay is closed
		if updatedModel.GetOverlay() != OverlayNone {
			t.Fatalf("overlay should be OverlayNone after pressing '?' to toggle off, got %v", updatedModel.GetOverlay())
		}
	})
}

// TestHelpOverlayContainsShortcuts verifies the help overlay contains keyboard shortcuts.
func TestHelpOverlayContainsShortcuts(t *testing.T) {
	model := NewModel(nil)
	model.overlay = OverlayHelp

	view := model.renderHelpOverlay()

	// Check for essential shortcuts
	shortcuts := []string{"↑/k", "↓/j", "enter", "q", "esc", "c", "d", "x", "?"}
	for _, shortcut := range shortcuts {
		if !containsString(view, shortcut) {
			t.Errorf("help overlay should contain shortcut %q", shortcut)
		}
	}
}

// containsString checks if a string contains a substring.
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && (s[0:len(substr)] == substr || containsString(s[1:], substr)))
}
