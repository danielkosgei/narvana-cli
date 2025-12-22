package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/narvanalabs/narvana-cli/internal/api"
	"pgregory.net/rapid"
)

// **Feature: narvana-cli-tui, Property 10: TUI Dashboard Displays Application Information**
// **Validates: Requirements 5.2**
func TestDashboardDisplaysApplicationInformation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a list of apps (1-10 apps)
		numApps := rapid.IntRange(1, 10).Draw(t, "numApps")
		apps := make([]api.App, numApps)

		for i := 0; i < numApps; i++ {
			apps[i] = generateApp(t, i)
		}

		// Create dashboard and set apps
		dashboard := NewDashboard(nil)
		dashboard.SetApps(apps)

		// Render the view
		view := dashboard.View()

		// Get the actual column width used by the dashboard
		// When width is 0 (default in tests), CalculateColumnWidths returns minimum widths
		nameWidth, _, _, _ := CalculateColumnWidths(dashboard.width)

		// Verify each app's information is present in the view
		for _, app := range apps {
			// Check name is present (truncated based on column width)
			// The dashboard uses dynamic column widths based on terminal width
			truncatedName := TruncateName(app.Name, nameWidth)
			if !strings.Contains(view, truncatedName) {
				t.Fatalf("view should contain app name %q (truncated from %q), got:\n%s", truncatedName, app.Name, view)
			}

			// Check status is present
			if !strings.Contains(view, string(app.Status)) {
				t.Fatalf("view should contain app status %q for app %q, got:\n%s", app.Status, app.Name, view)
			}

			// Check service count is present (as a number in the row)
			if !containsServiceCount(view, app.ServiceCount) {
				t.Fatalf("view should contain service count %d for app %q, got:\n%s", app.ServiceCount, app.Name, view)
			}

			// Check last deploy time is present (either "Never" or a relative time)
			if app.LastDeployAt != nil {
				relTime := formatRelativeTime(*app.LastDeployAt)
				if !strings.Contains(view, relTime) {
					t.Fatalf("view should contain last deploy time %q for app %q, got:\n%s", relTime, app.Name, view)
				}
			} else {
				// For apps without last deploy, "Never" should appear somewhere in their row
				// We verify this by checking the view contains "Never"
				if !strings.Contains(view, "Never") {
					t.Fatalf("view should contain 'Never' for app %q with no last deploy, got:\n%s", app.Name, view)
				}
			}
		}
	})
}

// generateApp generates a random App for testing.
func generateApp(t *rapid.T, index int) api.App {
	// Generate app name (lowercase alphanumeric with hyphens)
	name := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

	// Generate status
	statuses := []api.AppStatus{
		api.AppStatusRunning,
		api.AppStatusDeploying,
		api.AppStatusStopped,
		api.AppStatusFailed,
	}
	status := statuses[rapid.IntRange(0, len(statuses)-1).Draw(t, "statusIndex")]

	// Generate service count
	serviceCount := rapid.IntRange(0, 20).Draw(t, "serviceCount")

	// Generate timestamps
	now := time.Now()
	createdAt := now.Add(-time.Duration(rapid.IntRange(1, 365).Draw(t, "createdDaysAgo")) * 24 * time.Hour)
	updatedAt := createdAt.Add(time.Duration(rapid.IntRange(0, 30).Draw(t, "updatedDaysAfterCreate")) * 24 * time.Hour)

	// Optionally generate last deploy time
	var lastDeployAt *time.Time
	if rapid.Bool().Draw(t, "hasLastDeploy") {
		deployTime := now.Add(-time.Duration(rapid.IntRange(0, 30).Draw(t, "deployDaysAgo")) * 24 * time.Hour)
		lastDeployAt = &deployTime
	}

	return api.App{
		ID:           rapid.StringMatching(`[a-f0-9]{8}`).Draw(t, "appID"),
		Name:         name,
		Status:       status,
		ServiceCount: serviceCount,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
		LastDeployAt: lastDeployAt,
	}
}

// containsServiceCount checks if the view contains the service count number.
func containsServiceCount(view string, count int) bool {
	// The service count appears as a number in the formatted row
	// We check if the string representation of the count appears in the view
	countStr := fmt.Sprintf("%d", count)
	return strings.Contains(view, countStr)
}


// **Feature: narvana-cli-tui, Property 11: TUI Navigation Updates Cursor Position**
// **Validates: Requirements 5.3**
func TestTUINavigationUpdatesCursorPosition(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a list of apps (1-20 apps)
		numApps := rapid.IntRange(1, 20).Draw(t, "numApps")
		apps := make([]api.App, numApps)
		for i := 0; i < numApps; i++ {
			apps[i] = generateApp(t, i)
		}

		// Generate initial cursor position (valid range: 0 to numApps-1)
		initialCursor := rapid.IntRange(0, numApps-1).Draw(t, "initialCursor")

		// Create dashboard and set state
		dashboard := NewDashboard(nil)
		dashboard.SetApps(apps)
		dashboard.SetCursor(initialCursor)

		// Test 'j' key (move down)
		dashboardJ := dashboard
		modelJ, _ := dashboardJ.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		dashboardAfterJ := modelJ.(DashboardModel)
		expectedCursorJ := min(initialCursor+1, numApps-1)
		if dashboardAfterJ.GetCursor() != expectedCursorJ {
			t.Fatalf("after 'j' key: expected cursor %d, got %d (numApps=%d, initial=%d)",
				expectedCursorJ, dashboardAfterJ.GetCursor(), numApps, initialCursor)
		}

		// Test 'down' key (move down)
		dashboardDown := dashboard
		modelDown, _ := dashboardDown.Update(tea.KeyMsg{Type: tea.KeyDown})
		dashboardAfterDown := modelDown.(DashboardModel)
		expectedCursorDown := min(initialCursor+1, numApps-1)
		if dashboardAfterDown.GetCursor() != expectedCursorDown {
			t.Fatalf("after 'down' key: expected cursor %d, got %d (numApps=%d, initial=%d)",
				expectedCursorDown, dashboardAfterDown.GetCursor(), numApps, initialCursor)
		}

		// Test 'k' key (move up)
		dashboardK := dashboard
		modelK, _ := dashboardK.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
		dashboardAfterK := modelK.(DashboardModel)
		expectedCursorK := max(initialCursor-1, 0)
		if dashboardAfterK.GetCursor() != expectedCursorK {
			t.Fatalf("after 'k' key: expected cursor %d, got %d (numApps=%d, initial=%d)",
				expectedCursorK, dashboardAfterK.GetCursor(), numApps, initialCursor)
		}

		// Test 'up' key (move up)
		dashboardUp := dashboard
		modelUp, _ := dashboardUp.Update(tea.KeyMsg{Type: tea.KeyUp})
		dashboardAfterUp := modelUp.(DashboardModel)
		expectedCursorUp := max(initialCursor-1, 0)
		if dashboardAfterUp.GetCursor() != expectedCursorUp {
			t.Fatalf("after 'up' key: expected cursor %d, got %d (numApps=%d, initial=%d)",
				expectedCursorUp, dashboardAfterUp.GetCursor(), numApps, initialCursor)
		}
	})
}

// min returns the minimum of two integers.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// max returns the maximum of two integers.
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}


// **Feature: tui-api-alignment, Property 5: Name Truncation Correctness**
// **Validates: Requirements 5.1, 5.2**
// For any app or service name and column width, if the name length exceeds the column width,
// the displayed name SHALL be truncated to (width - 3) characters followed by "...".
func TestNameTruncationCorrectness(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random name (1-100 characters)
		name := rapid.StringMatching(`[a-zA-Z0-9-]{1,100}`).Draw(t, "name")
		// Generate a random column width (1-50)
		width := rapid.IntRange(1, 50).Draw(t, "width")

		result := TruncateName(name, width)

		// Property 1: Result length should never exceed width
		if len(result) > width {
			t.Fatalf("truncated name length %d exceeds width %d: name=%q, result=%q",
				len(result), width, name, result)
		}

		// Property 2: If name fits within width, it should be unchanged
		if len(name) <= width {
			if result != name {
				t.Fatalf("name %q fits within width %d but was modified to %q",
					name, width, result)
			}
		}

		// Property 3: If name exceeds width and width > 3, result should end with "..."
		if len(name) > width && width > 3 {
			if !strings.HasSuffix(result, "...") {
				t.Fatalf("truncated name should end with '...' when width > 3: name=%q, width=%d, result=%q",
					name, width, result)
			}
			// The truncated part should be (width - 3) characters from the original name
			expectedPrefix := name[:width-3]
			if !strings.HasPrefix(result, expectedPrefix) {
				t.Fatalf("truncated name should start with first %d chars of original: name=%q, width=%d, result=%q, expected prefix=%q",
					width-3, name, width, result, expectedPrefix)
			}
		}

		// Property 4: For very short widths (<=3), just truncate without ellipsis
		if len(name) > width && width <= 3 {
			expected := name[:width]
			if result != expected {
				t.Fatalf("for width <= 3, should truncate without ellipsis: name=%q, width=%d, result=%q, expected=%q",
					name, width, result, expected)
			}
		}
	})
}

// TestNameTruncationEdgeCases tests edge cases for name truncation.
func TestNameTruncationEdgeCases(t *testing.T) {
	// Test zero width
	result := TruncateName("test", 0)
	if result != "" {
		t.Fatalf("expected empty string for width 0, got %q", result)
	}

	// Test negative width
	result = TruncateName("test", -1)
	if result != "" {
		t.Fatalf("expected empty string for negative width, got %q", result)
	}

	// Test empty name
	result = TruncateName("", 10)
	if result != "" {
		t.Fatalf("expected empty string for empty name, got %q", result)
	}

	// Test exact fit
	result = TruncateName("test", 4)
	if result != "test" {
		t.Fatalf("expected 'test' for exact fit, got %q", result)
	}

	// Test width of 1
	result = TruncateName("test", 1)
	if result != "t" {
		t.Fatalf("expected 't' for width 1, got %q", result)
	}

	// Test width of 3
	result = TruncateName("testing", 3)
	if result != "tes" {
		t.Fatalf("expected 'tes' for width 3, got %q", result)
	}

	// Test width of 4 (first case where ellipsis is used)
	result = TruncateName("testing", 4)
	if result != "t..." {
		t.Fatalf("expected 't...' for width 4, got %q", result)
	}
}


// **Feature: tui-api-alignment, Property 6: Column Width Responsiveness**
// **Validates: Requirements 5.3, 5.4**
// For any terminal width, the dashboard column widths SHALL sum to less than or equal
// to the terminal width (when terminal is wide enough), and each column SHALL have
// a minimum width of 10 characters.
func TestColumnWidthResponsiveness(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random terminal width (40-300 to ensure minimum total can be satisfied)
		// Note: 40 = 4 columns * 10 minimum width
		terminalWidth := rapid.IntRange(40, 300).Draw(t, "terminalWidth")

		nameWidth, statusWidth, svcWidth, deployWidth := CalculateColumnWidths(terminalWidth)

		// Property 1: Total width should not exceed terminal width
		totalWidth := nameWidth + statusWidth + svcWidth + deployWidth
		if totalWidth > terminalWidth {
			t.Fatalf("total column width %d exceeds terminal width %d: name=%d, status=%d, svc=%d, deploy=%d",
				totalWidth, terminalWidth, nameWidth, statusWidth, svcWidth, deployWidth)
		}

		// Property 2: Each column should have minimum width of MinColumnWidth (10)
		if nameWidth < MinColumnWidth {
			t.Fatalf("name column width %d is less than minimum %d (terminal width=%d)",
				nameWidth, MinColumnWidth, terminalWidth)
		}
		if statusWidth < MinColumnWidth {
			t.Fatalf("status column width %d is less than minimum %d (terminal width=%d)",
				statusWidth, MinColumnWidth, terminalWidth)
		}
		if svcWidth < MinColumnWidth {
			t.Fatalf("services column width %d is less than minimum %d (terminal width=%d)",
				svcWidth, MinColumnWidth, terminalWidth)
		}
		if deployWidth < MinColumnWidth {
			t.Fatalf("deploy column width %d is less than minimum %d (terminal width=%d)",
				deployWidth, MinColumnWidth, terminalWidth)
		}

		// Property 3: Widths should be positive
		if nameWidth <= 0 || statusWidth <= 0 || svcWidth <= 0 || deployWidth <= 0 {
			t.Fatalf("all column widths should be positive: name=%d, status=%d, svc=%d, deploy=%d",
				nameWidth, statusWidth, svcWidth, deployWidth)
		}
	})
}

// TestColumnWidthNarrowTerminal tests behavior for very narrow terminals.
// When terminal width < minimum total (40), columns use minimum widths for usability.
func TestColumnWidthNarrowTerminal(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a narrow terminal width (1-39)
		terminalWidth := rapid.IntRange(1, 39).Draw(t, "terminalWidth")

		nameWidth, statusWidth, svcWidth, deployWidth := CalculateColumnWidths(terminalWidth)

		// For narrow terminals, columns should still have minimum widths for usability
		if nameWidth < MinColumnWidth {
			t.Fatalf("name column width %d is less than minimum %d (narrow terminal width=%d)",
				nameWidth, MinColumnWidth, terminalWidth)
		}
		if statusWidth < MinColumnWidth {
			t.Fatalf("status column width %d is less than minimum %d (narrow terminal width=%d)",
				statusWidth, MinColumnWidth, terminalWidth)
		}
		if svcWidth < MinColumnWidth {
			t.Fatalf("services column width %d is less than minimum %d (narrow terminal width=%d)",
				svcWidth, MinColumnWidth, terminalWidth)
		}
		if deployWidth < MinColumnWidth {
			t.Fatalf("deploy column width %d is less than minimum %d (narrow terminal width=%d)",
				deployWidth, MinColumnWidth, terminalWidth)
		}
	})
}

// TestColumnWidthEdgeCases tests edge cases for column width calculation.
func TestColumnWidthEdgeCases(t *testing.T) {
	// Test very narrow terminal (less than minimum total)
	nameWidth, statusWidth, svcWidth, deployWidth := CalculateColumnWidths(30)
	if nameWidth < MinColumnWidth || statusWidth < MinColumnWidth || svcWidth < MinColumnWidth || deployWidth < MinColumnWidth {
		t.Fatalf("columns should have minimum width even for narrow terminals: name=%d, status=%d, svc=%d, deploy=%d",
			nameWidth, statusWidth, svcWidth, deployWidth)
	}

	// Test zero width
	nameWidth, statusWidth, svcWidth, deployWidth = CalculateColumnWidths(0)
	if nameWidth < MinColumnWidth || statusWidth < MinColumnWidth || svcWidth < MinColumnWidth || deployWidth < MinColumnWidth {
		t.Fatalf("columns should have minimum width for zero terminal width: name=%d, status=%d, svc=%d, deploy=%d",
			nameWidth, statusWidth, svcWidth, deployWidth)
	}

	// Test exact minimum width (40 = 4 columns * 10 minimum)
	nameWidth, statusWidth, svcWidth, deployWidth = CalculateColumnWidths(40)
	totalWidth := nameWidth + statusWidth + svcWidth + deployWidth
	if totalWidth > 40 {
		t.Fatalf("total width %d should not exceed terminal width 40", totalWidth)
	}

	// Test wide terminal
	nameWidth, statusWidth, svcWidth, deployWidth = CalculateColumnWidths(200)
	totalWidth = nameWidth + statusWidth + svcWidth + deployWidth
	if totalWidth > 200 {
		t.Fatalf("total width %d should not exceed terminal width 200", totalWidth)
	}
	// Name column should get more space in wide terminals
	if nameWidth <= MinColumnWidth {
		t.Fatalf("name column should be wider than minimum in wide terminal: got %d", nameWidth)
	}
}
