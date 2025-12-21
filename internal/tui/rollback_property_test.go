package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/narvanalabs/narvana-cli/internal/api"
	"pgregory.net/rapid"
)

// **Feature: tui-full-features, Property 9: Rollback List Shows Required Fields**
// **Validates: Requirements 4.2**
// For any list of deployments in the rollback view, each rendered deployment entry
// SHALL contain version, status, and timestamp.
func TestRollbackListShowsRequiredFields(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Generate a random number of deployments (1-10)
		numDeployments := rapid.IntRange(1, 10).Draw(t, "numDeployments")
		deployments := make([]api.Deployment, numDeployments)

		// Generate random deployments with valid data
		statuses := []api.DeploymentStatus{
			api.DeployStatusPending,
			api.DeployStatusBuilding,
			api.DeployStatusDeploying,
			api.DeployStatusSucceeded,
			api.DeployStatusFailed,
		}

		for i := 0; i < numDeployments; i++ {
			statusIdx := rapid.IntRange(0, len(statuses)-1).Draw(t, "statusIdx")
			// Generate a version string (e.g., v1.0.0 or commit hash)
			version := rapid.StringMatching(`v[0-9]+\.[0-9]+\.[0-9]+`).Draw(t, "version")
			// Generate a timestamp within the last year
			daysAgo := rapid.IntRange(0, 365).Draw(t, "daysAgo")
			timestamp := time.Now().AddDate(0, 0, -daysAgo)

			deployments[i] = api.Deployment{
				ID:        rapid.StringMatching(`[a-f0-9]{8}`).Draw(t, "deployID"),
				AppName:   appName,
				Version:   version,
				Status:    statuses[statusIdx],
				CreatedAt: timestamp,
			}
		}

		// Create a rollback model with the deployments
		model := NewRollbackModel(appName, nil)
		model.SetDeployments(deployments)

		// Render the view
		view := model.View()

		// Verify each deployment's required fields are present in the rendered output
		for _, deployment := range deployments {
			// Check version is present (may be truncated)
			versionPresent := false
			if len(deployment.Version) <= 12 {
				versionPresent = strings.Contains(view, deployment.Version)
			} else {
				// Version is truncated to 9 chars + "..."
				truncatedVersion := deployment.Version[:9] + "..."
				versionPresent = strings.Contains(view, truncatedVersion)
			}
			if !versionPresent {
				t.Fatalf("rollback view should contain version %q (or truncated form)", deployment.Version)
			}

			// Check status is present
			statusStr := string(deployment.Status)
			if !strings.Contains(view, statusStr) {
				t.Fatalf("rollback view should contain status %q", statusStr)
			}

			// Check timestamp is present (format: "Jan 2, 15:04")
			timestampStr := deployment.CreatedAt.Format("Jan 2, 15:04")
			if !strings.Contains(view, timestampStr) {
				t.Fatalf("rollback view should contain timestamp %q", timestampStr)
			}
		}
	})
}

// TestRollbackKeyboardTrigger verifies that pressing 'r' in app detail view opens rollback view.
func TestRollbackKeyboardTrigger(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Create an app
		app := &api.App{
			ID:     rapid.StringMatching(`[a-f0-9]{8}`).Draw(t, "appID"),
			Name:   appName,
			Status: api.AppStatusRunning,
		}

		// Create a model in app detail view
		model := NewModel(nil)
		model.viewState = ViewAppDetail
		model.appDetail = NewAppDetail(app, nil)
		model.overlay = OverlayNone

		// Verify we're in app detail view
		if model.GetViewState() != ViewAppDetail {
			t.Fatal("should be in app detail view")
		}

		// Send 'r' key to the app detail view
		rKeyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}}

		// Forward to app detail to get the openRollbackViewMsg
		appDetailModel, cmd := model.appDetail.Update(rKeyMsg)
		model.appDetail = appDetailModel.(AppDetailModel)

		// Execute the command to get the message
		if cmd == nil {
			t.Fatal("pressing 'r' should return a command")
		}
		msg := cmd()

		// Verify the message is openRollbackViewMsg with correct app name
		rollbackMsg, ok := msg.(openRollbackViewMsg)
		if !ok {
			t.Fatalf("pressing 'r' should return openRollbackViewMsg, got %T", msg)
		}

		if rollbackMsg.appName != appName {
			t.Fatalf("rollback view should be for app %q, got %q", appName, rollbackMsg.appName)
		}

		// Now send the message to the main model
		newModel, _ := model.Update(msg)
		updatedModel := newModel.(Model)

		// Verify we're now in rollback view
		if updatedModel.GetViewState() != ViewRollback {
			t.Fatalf("should be in rollback view after pressing 'r', got %v", updatedModel.GetViewState())
		}

		// Verify the rollback model has the correct app name
		if updatedModel.GetRollback().GetAppName() != appName {
			t.Fatalf("rollback model should have app name %q, got %q", appName, updatedModel.GetRollback().GetAppName())
		}
	})
}

// TestRollbackEmptyList verifies the rollback view handles empty deployment list.
func TestRollbackEmptyList(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Create a rollback model with no deployments
		model := NewRollbackModel(appName, nil)
		model.SetDeployments([]api.Deployment{})

		// Render the view
		view := model.View()

		// Should show "No deployments found" message
		if !strings.Contains(view, "No deployments found") {
			t.Fatal("rollback view should show 'No deployments found' when empty")
		}
	})
}

// TestRollbackNavigation verifies cursor navigation in rollback view.
func TestRollbackNavigation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Generate a random number of deployments (2-10)
		numDeployments := rapid.IntRange(2, 10).Draw(t, "numDeployments")
		deployments := make([]api.Deployment, numDeployments)

		for i := 0; i < numDeployments; i++ {
			deployments[i] = api.Deployment{
				ID:        rapid.StringMatching(`[a-f0-9]{8}`).Draw(t, "deployID"),
				AppName:   appName,
				Version:   rapid.StringMatching(`v[0-9]+\.[0-9]+\.[0-9]+`).Draw(t, "version"),
				Status:    api.DeployStatusSucceeded,
				CreatedAt: time.Now(),
			}
		}

		// Create a rollback model with deployments
		model := NewRollbackModel(appName, nil)
		model.SetDeployments(deployments)

		// Initial cursor should be at 0
		if model.GetCursor() != 0 {
			t.Fatalf("initial cursor should be 0, got %d", model.GetCursor())
		}

		// Press 'j' to move down
		jKeyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
		newModel, _ := model.Update(jKeyMsg)
		model = newModel.(RollbackModel)

		// Cursor should be at 1
		if model.GetCursor() != 1 {
			t.Fatalf("cursor should be 1 after pressing 'j', got %d", model.GetCursor())
		}

		// Press 'k' to move up
		kKeyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}}
		newModel, _ = model.Update(kKeyMsg)
		model = newModel.(RollbackModel)

		// Cursor should be back at 0
		if model.GetCursor() != 0 {
			t.Fatalf("cursor should be 0 after pressing 'k', got %d", model.GetCursor())
		}
	})
}


// TestRollbackSelectionTriggersConfirmation verifies that selecting a deployment opens confirmation dialog.
func TestRollbackSelectionTriggersConfirmation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Generate a random number of deployments (1-10)
		numDeployments := rapid.IntRange(1, 10).Draw(t, "numDeployments")
		deployments := make([]api.Deployment, numDeployments)

		for i := 0; i < numDeployments; i++ {
			deployments[i] = api.Deployment{
				ID:        rapid.StringMatching(`[a-f0-9]{8}`).Draw(t, "deployID"),
				AppName:   appName,
				Version:   rapid.StringMatching(`v[0-9]+\.[0-9]+\.[0-9]+`).Draw(t, "version"),
				Status:    api.DeployStatusSucceeded,
				CreatedAt: time.Now(),
			}
		}

		// Select a random deployment
		selectedIdx := rapid.IntRange(0, numDeployments-1).Draw(t, "selectedIdx")

		// Create a rollback model with deployments
		rollbackModel := NewRollbackModel(appName, nil)
		rollbackModel.SetDeployments(deployments)
		rollbackModel.SetCursor(selectedIdx)

		// Create main model in rollback view
		model := NewModel(nil)
		model.viewState = ViewRollback
		model.rollback = rollbackModel
		model.overlay = OverlayNone

		// Press Enter to select the deployment
		enterKeyMsg := tea.KeyMsg{Type: tea.KeyEnter}

		// Forward to rollback view to get the rollbackSelectedMsg
		newRollback, cmd := model.rollback.Update(enterKeyMsg)
		model.rollback = newRollback.(RollbackModel)

		// Execute the command to get the message
		if cmd == nil {
			t.Fatal("pressing Enter should return a command")
		}
		msg := cmd()

		// Verify the message is rollbackSelectedMsg
		selectedMsg, ok := msg.(rollbackSelectedMsg)
		if !ok {
			t.Fatalf("pressing Enter should return rollbackSelectedMsg, got %T", msg)
		}

		// Verify the message contains correct app name and version
		expectedVersion := deployments[selectedIdx].Version
		if selectedMsg.appName != appName {
			t.Fatalf("rollback message should have app name %q, got %q", appName, selectedMsg.appName)
		}
		if selectedMsg.version != expectedVersion {
			t.Fatalf("rollback message should have version %q, got %q", expectedVersion, selectedMsg.version)
		}

		// Now send the message to the main model
		newModel, _ := model.Update(msg)
		updatedModel := newModel.(Model)

		// Verify overlay is now OverlayRollbackConfirm
		if updatedModel.GetOverlay() != OverlayRollbackConfirm {
			t.Fatalf("overlay should be OverlayRollbackConfirm after selecting deployment, got %v", updatedModel.GetOverlay())
		}

		// Verify pending rollback info is set
		if updatedModel.GetPendingRollbackApp() != appName {
			t.Fatalf("pending rollback app should be %q, got %q", appName, updatedModel.GetPendingRollbackApp())
		}
		if updatedModel.GetPendingRollbackVersion() != expectedVersion {
			t.Fatalf("pending rollback version should be %q, got %q", expectedVersion, updatedModel.GetPendingRollbackVersion())
		}

		// Verify dialog contains app name and version
		dialog := updatedModel.GetDialog()
		dialogMessage := dialog.GetMessage()
		if !strings.Contains(dialogMessage, appName) {
			t.Fatalf("dialog message should contain app name %q, got %q", appName, dialogMessage)
		}
		if !strings.Contains(dialogMessage, expectedVersion) {
			t.Fatalf("dialog message should contain version %q, got %q", expectedVersion, dialogMessage)
		}
	})
}

// TestRollbackConfirmationTriggersAPI verifies that confirming rollback triggers API call.
func TestRollbackConfirmationTriggersAPI(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name and version
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")
		version := rapid.StringMatching(`v[0-9]+\.[0-9]+\.[0-9]+`).Draw(t, "version")

		// Create a model with rollback confirmation dialog active
		model := NewModel(nil)
		model.viewState = ViewRollback
		model.overlay = OverlayRollbackConfirm
		model.pendingRollbackApp = appName
		model.pendingRollbackVersion = version
		model.dialog = NewConfirmDialog(
			"Confirm Rollback",
			"Are you sure you want to rollback '"+appName+"' to version '"+version+"'?",
		)

		// Verify the pending rollback info is set
		if model.GetPendingRollbackApp() != appName {
			t.Fatalf("pending rollback app should be %q, got %q", appName, model.GetPendingRollbackApp())
		}

		// Send 'y' key to confirm the dialog
		confirmMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}}
		newModel, cmd := model.Update(confirmMsg)
		updatedModel := newModel.(Model)

		// Verify overlay is showing loading indicator after confirmation
		if updatedModel.GetOverlay() != OverlayLoading {
			t.Fatalf("overlay should be OverlayLoading after confirmation, got %v", updatedModel.GetOverlay())
		}

		// Verify loading state is set
		if !updatedModel.IsLoading() {
			t.Fatal("loading should be true after confirming rollback")
		}

		// Verify a command was returned (the rollback API call)
		if cmd == nil {
			t.Fatal("confirming rollback should return a command to call the API")
		}

		// Execute the command - it should return a rollback message
		msg := cmd()

		// Helper function to check if a message is a rollback-related message
		foundRollbackMsg := false
		var checkMsg func(m tea.Msg) bool
		checkMsg = func(m tea.Msg) bool {
			switch rm := m.(type) {
			case rollbackErrorMsg:
				if rm.appName != appName {
					t.Fatalf("rollback error message should contain app name %q, got %q", appName, rm.appName)
				}
				return true
			case rollbackStartedMsg:
				if rm.appName != appName {
					t.Fatalf("rollback started message should contain app name %q, got %q", appName, rm.appName)
				}
				return true
			case tea.BatchMsg:
				// Check each command in the batch
				for _, c := range rm {
					if c != nil {
						if checkMsg(c()) {
							return true
						}
					}
				}
			}
			return false
		}

		foundRollbackMsg = checkMsg(msg)
		if !foundRollbackMsg {
			t.Fatalf("confirming rollback should trigger rollback API command")
		}
	})
}

// TestRollbackCancellationDoesNotTriggerAPI verifies that cancelling rollback does not trigger API.
func TestRollbackCancellationDoesNotTriggerAPI(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name and version
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")
		version := rapid.StringMatching(`v[0-9]+\.[0-9]+\.[0-9]+`).Draw(t, "version")

		// Create a model with rollback confirmation dialog active
		model := NewModel(nil)
		model.viewState = ViewRollback
		model.overlay = OverlayRollbackConfirm
		model.pendingRollbackApp = appName
		model.pendingRollbackVersion = version
		model.dialog = NewConfirmDialog(
			"Confirm Rollback",
			"Are you sure you want to rollback '"+appName+"' to version '"+version+"'?",
		)

		// Send 'n' key to cancel the dialog
		cancelMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}}
		newModel, cmd := model.Update(cancelMsg)
		updatedModel := newModel.(Model)

		// Verify overlay is closed after cancellation
		if updatedModel.GetOverlay() != OverlayNone {
			t.Fatalf("overlay should be OverlayNone after cancellation, got %v", updatedModel.GetOverlay())
		}

		// Verify pending rollback info is cleared
		if updatedModel.GetPendingRollbackApp() != "" {
			t.Fatalf("pending rollback app should be cleared after cancellation, got %q", updatedModel.GetPendingRollbackApp())
		}
		if updatedModel.GetPendingRollbackVersion() != "" {
			t.Fatalf("pending rollback version should be cleared after cancellation, got %q", updatedModel.GetPendingRollbackVersion())
		}

		// Verify no rollback command was returned
		if cmd != nil {
			msg := cmd()
			// The only command should be DialogCancelledMsg, not a rollback command
			if _, ok := msg.(rollbackStartedMsg); ok {
				t.Fatal("cancelling rollback should not trigger rollback API")
			}
			if _, ok := msg.(rollbackErrorMsg); ok {
				t.Fatal("cancelling rollback should not trigger rollback API")
			}
		}
	})
}
