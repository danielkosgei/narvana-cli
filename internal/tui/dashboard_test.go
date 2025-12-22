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

		// Verify each app's information is present in the view
		for _, app := range apps {
			// Check name is present (truncated based on column width)
			// The dashboard uses dynamic column widths based on terminal width
			// When width is 0 (default in tests), it uses nameWidth=15
			truncatedName := truncateString(app.Name, 15)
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
