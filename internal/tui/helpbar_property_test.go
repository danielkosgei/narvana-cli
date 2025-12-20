package tui

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// **Feature: tui-full-features, Property 15: Help Bar Shows View-Specific Shortcuts**
// **Validates: Requirements 9.1**
// For any view state, the help bar SHALL display keyboard shortcuts relevant to that view.
func TestHelpBarShowsViewSpecificShortcuts(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random view state
		viewType := rapid.IntRange(0, 4).Draw(t, "viewType")

		var helpItems []HelpItem
		var expectedKeys []string

		switch viewType {
		case 0:
			// Dashboard view
			helpItems = DashboardHelpItems()
			expectedKeys = []string{"c", "d", "x", "q"} // create, deploy, delete, quit
		case 1:
			// App detail view
			helpItems = AppDetailHelpItems()
			expectedKeys = []string{"d", "r", "s", "R", "e"} // deploy, rollback, scale, restart, secrets
		case 2:
			// Secrets view
			helpItems = SecretsViewHelpItems()
			expectedKeys = []string{"a", "d", "q"} // add, delete, back
		case 3:
			// Log viewer
			helpItems = LogViewerHelpItems()
			expectedKeys = []string{"g", "G", "f", "q"} // top, bottom, filter, back
		case 4:
			// Rollback view
			helpItems = RollbackViewHelpItems()
			expectedKeys = []string{"enter", "q", "esc"} // select, back, cancel
		}

		// Create help bar
		helpBar := NewHelpBarModel(helpItems)

		// Render the help bar
		view := helpBar.View()

		// Verify all expected keys are present in the rendered output
		for _, key := range expectedKeys {
			if !strings.Contains(view, key) {
				t.Fatalf("help bar for view type %d should contain key %q, got:\n%s", viewType, key, view)
			}
		}

		// Verify the help bar items match what we set
		items := helpBar.GetItems()
		if len(items) != len(helpItems) {
			t.Fatalf("expected %d help items, got %d", len(helpItems), len(items))
		}
	})
}

// TestHelpBarRendersAllItems verifies that all help items are rendered.
func TestHelpBarRendersAllItems(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate random help items
		numItems := rapid.IntRange(1, 5).Draw(t, "numItems")
		items := make([]HelpItem, numItems)

		for i := 0; i < numItems; i++ {
			items[i] = HelpItem{
				Key:  rapid.StringMatching(`[a-z]`).Draw(t, "key"),
				Desc: rapid.StringMatching(`[a-z]{3,10}`).Draw(t, "desc"),
			}
		}

		helpBar := NewHelpBarModel(items)
		view := helpBar.View()

		// Verify each item's key and description appear in the view
		for _, item := range items {
			if !strings.Contains(view, item.Key) {
				t.Fatalf("help bar should contain key %q, got:\n%s", item.Key, view)
			}
			if !strings.Contains(view, item.Desc) {
				t.Fatalf("help bar should contain description %q, got:\n%s", item.Desc, view)
			}
		}
	})
}

// TestHelpBarEmptyItems verifies empty help bar renders empty string.
func TestHelpBarEmptyItems(t *testing.T) {
	helpBar := NewHelpBarModel([]HelpItem{})
	view := helpBar.View()

	if view != "" {
		t.Fatalf("empty help bar should render empty string, got: %q", view)
	}
}

// TestHelpBarSetItems verifies SetItems updates the help bar.
func TestHelpBarSetItems(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Start with dashboard items
		helpBar := NewHelpBarModel(DashboardHelpItems())

		// Switch to app detail items
		helpBar.SetItems(AppDetailHelpItems())

		items := helpBar.GetItems()
		expected := AppDetailHelpItems()

		if len(items) != len(expected) {
			t.Fatalf("expected %d items after SetItems, got %d", len(expected), len(items))
		}

		// Verify the view contains app detail specific keys
		view := helpBar.View()
		if !strings.Contains(view, "rollback") {
			t.Fatalf("help bar should contain 'rollback' after switching to app detail, got:\n%s", view)
		}
	})
}
