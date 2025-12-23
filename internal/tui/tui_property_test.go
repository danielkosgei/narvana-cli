package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/narvanalabs/narvana-cli/internal/api"
	"pgregory.net/rapid"
)

// **Feature: tui-full-features, Property 1: Create Form Keyboard Trigger**
// **Validates: Requirements 1.1**
// For any dashboard state with apps loaded, pressing 'c' SHALL transition
// the overlay state to show the create app form.
func TestCreateFormKeyboardTrigger(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random number of apps (0-10)
		numApps := rapid.IntRange(0, 10).Draw(t, "numApps")
		apps := make([]api.App, numApps)
		for i := 0; i < numApps; i++ {
			apps[i] = api.App{
				ID:     rapid.StringMatching(`[a-f0-9]{8}`).Draw(t, "appID"),
				Name:   rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName"),
				Status: api.AppStatusRunning,
			}
		}

		// Create a model on the dashboard with no overlay
		model := NewModel(nil)
		model.viewState = ViewDashboard
		model.overlay = OverlayNone
		model.dashboard.SetApps(apps)

		// Verify no overlay is active initially
		if model.GetOverlay() != OverlayNone {
			t.Fatal("overlay should be OverlayNone initially")
		}

		// Send 'c' key to the dashboard
		cKeyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}}

		// First, forward to dashboard to get the openCreateAppFormMsg
		dashModel, cmd := model.dashboard.Update(cKeyMsg)
		model.dashboard = dashModel.(DashboardModel)

		// Execute the command to get the message
		if cmd == nil {
			t.Fatal("pressing 'c' should return a command")
		}
		msg := cmd()

		// Verify the message is openCreateAppFormMsg
		if _, ok := msg.(openCreateAppFormMsg); !ok {
			t.Fatalf("pressing 'c' should return openCreateAppFormMsg, got %T", msg)
		}

		// Now send the message to the main model
		newModel, _ := model.Update(msg)
		updatedModel := newModel.(Model)

		// Verify overlay is now OverlayCreateApp
		if updatedModel.GetOverlay() != OverlayCreateApp {
			t.Fatalf("overlay should be OverlayCreateApp after pressing 'c', got %v", updatedModel.GetOverlay())
		}

		// Verify the form has the correct fields
		form := updatedModel.GetForm()
		if form.Title != "Create Application" {
			t.Fatalf("form title should be 'Create Application', got %q", form.Title)
		}

		// Verify form has only Name field (Git Repo removed - services are added separately)
		if len(form.Fields) != 1 {
			t.Fatalf("form should have 1 field, got %d", len(form.Fields))
		}

		if form.Fields[0].Label != "Name" {
			t.Fatalf("first field should be 'Name', got %q", form.Fields[0].Label)
		}
	})
}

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
	// Make sure the help model is visible and has the right context
	model.helpModel.SetContext(HelpContextDashboard)
	model.helpModel = model.helpModel.Show()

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


// **Feature: tui-full-features, Property 17: Quit Navigation**
// **Validates: Requirements 9.3**
// For any view state that is not the dashboard, pressing 'q' SHALL return to the previous view.
// On dashboard, pressing 'q' SHALL quit the application.
func TestQuitNavigation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a non-dashboard view
		views := []ViewState{ViewAppDetail, ViewLogs}
		viewIdx := rapid.IntRange(0, len(views)-1).Draw(t, "viewIdx")
		view := views[viewIdx]

		// Create a model in the given view state with history
		model := NewModel(nil)
		model.viewState = view
		model.overlay = OverlayNone
		model.viewHistory = []ViewState{ViewDashboard}

		// Send 'q' key
		quitMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
		newModel, _ := model.Update(quitMsg)
		updatedModel := newModel.(Model)

		// Should go back to dashboard (previous view)
		if updatedModel.GetViewState() != ViewDashboard {
			t.Fatalf("pressing 'q' from %v should go back to dashboard, got %v", view, updatedModel.GetViewState())
		}
	})
}

// TestQuitOnDashboardQuitsApp verifies that pressing 'q' on dashboard quits the app.
func TestQuitOnDashboardQuitsApp(t *testing.T) {
	model := NewModel(nil)
	model.viewState = ViewDashboard
	model.overlay = OverlayNone

	// Send 'q' key
	quitMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
	_, cmd := model.Update(quitMsg)

	// The command should be tea.Quit
	if cmd == nil {
		t.Fatal("pressing 'q' on dashboard should return a quit command")
	}

	// Execute the command and check if it's a quit message
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Fatalf("pressing 'q' on dashboard should return tea.Quit, got %T", msg)
	}
}

// TestQuitWithDeepHistory verifies navigation through multiple history levels.
func TestQuitWithDeepHistory(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a history depth
		historyDepth := rapid.IntRange(1, 5).Draw(t, "historyDepth")

		// Build a history
		history := make([]ViewState, historyDepth)
		for i := 0; i < historyDepth; i++ {
			if i == 0 {
				history[i] = ViewDashboard
			} else {
				// Alternate between AppDetail and Logs
				if i%2 == 1 {
					history[i] = ViewAppDetail
				} else {
					history[i] = ViewLogs
				}
			}
		}

		// Create a model with the history
		model := NewModel(nil)
		model.viewState = ViewLogs // Current view
		model.overlay = OverlayNone
		model.viewHistory = history

		// Press 'q' and verify we go back one level
		quitMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
		newModel, _ := model.Update(quitMsg)
		updatedModel := newModel.(Model)

		// Should be at the last item in history
		expectedView := history[len(history)-1]
		if updatedModel.GetViewState() != expectedView {
			t.Fatalf("expected view %v after going back, got %v", expectedView, updatedModel.GetViewState())
		}

		// History should be one shorter
		if len(updatedModel.GetViewHistory()) != historyDepth-1 {
			t.Fatalf("expected history length %d, got %d", historyDepth-1, len(updatedModel.GetViewHistory()))
		}
	})
}


// **Feature: tui-full-features, Property 5: Delete Triggers API on Confirm**
// **Validates: Requirements 2.3**
// For any delete confirmation that is confirmed, the model SHALL trigger
// a delete API command for the selected application.
func TestDeleteTriggersAPIOnConfirm(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name (valid format)
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Create a model with the delete dialog overlay active
		model := NewModel(nil)
		model.viewState = ViewDashboard
		model.overlay = OverlayDeleteApp
		model.pendingDeleteApp = appName
		model.dialog = NewConfirmDialog(
			"Delete Application",
			"Are you sure you want to delete '"+appName+"'?",
		)

		// Verify the pending delete app is set
		if model.GetPendingDeleteApp() != appName {
			t.Fatalf("pending delete app should be %q, got %q", appName, model.GetPendingDeleteApp())
		}

		// Send 'y' key to confirm the dialog
		confirmMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}}
		newModel, cmd := model.Update(confirmMsg)
		updatedModel := newModel.(Model)

		// Verify overlay is showing loading indicator after confirmation
		if updatedModel.GetOverlay() != OverlayLoading {
			t.Fatalf("overlay should be OverlayLoading after confirmation, got %v", updatedModel.GetOverlay())
		}

		// Verify a command was returned (the delete API call)
		if cmd == nil {
			t.Fatal("confirming delete should return a command to call the API")
		}

		// Execute the command - it may be a batch of commands
		msg := cmd()

		// Helper function to check if a message is a delete-related message
		foundDeleteMsg := false
		var checkMsg func(m tea.Msg) bool
		checkMsg = func(m tea.Msg) bool {
			switch dm := m.(type) {
			case appDeleteErrorMsg:
				if dm.appName != appName {
					t.Fatalf("delete error message should contain app name %q, got %q", appName, dm.appName)
				}
				return true
			case appDeletedMsg:
				if dm.appName != appName {
					t.Fatalf("delete success message should contain app name %q, got %q", appName, dm.appName)
				}
				return true
			case tea.BatchMsg:
				// Check each command in the batch
				for _, c := range dm {
					if c != nil {
						if checkMsg(c()) {
							return true
						}
					}
				}
			}
			return false
		}

		foundDeleteMsg = checkMsg(msg)
		if !foundDeleteMsg {
			t.Fatalf("confirming delete should trigger delete API command")
		}
	})
}

// TestDeleteCancelDoesNotTriggerAPI verifies that cancelling delete does not trigger API.
func TestDeleteCancelDoesNotTriggerAPI(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Create a model with the delete dialog overlay active
		model := NewModel(nil)
		model.viewState = ViewDashboard
		model.overlay = OverlayDeleteApp
		model.pendingDeleteApp = appName
		model.dialog = NewConfirmDialog(
			"Delete Application",
			"Are you sure you want to delete '"+appName+"'?",
		)

		// Send 'n' key to cancel the dialog
		cancelMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}}
		newModel, cmd := model.Update(cancelMsg)
		updatedModel := newModel.(Model)

		// Verify overlay is closed after cancellation
		if updatedModel.GetOverlay() != OverlayNone {
			t.Fatalf("overlay should be OverlayNone after cancellation, got %v", updatedModel.GetOverlay())
		}

		// Verify pending delete app is cleared
		if updatedModel.GetPendingDeleteApp() != "" {
			t.Fatalf("pending delete app should be cleared after cancellation, got %q", updatedModel.GetPendingDeleteApp())
		}

		// Verify no delete command was returned (only the dialog cancelled message)
		if cmd != nil {
			msg := cmd()
			// The only command should be DialogCancelledMsg, not a delete command
			if _, ok := msg.(appDeletedMsg); ok {
				t.Fatal("cancelling delete should not trigger delete API")
			}
			if _, ok := msg.(appDeleteErrorMsg); ok {
				t.Fatal("cancelling delete should not trigger delete API")
			}
		}
	})
}

// TestDeleteKeyboardTrigger verifies that pressing 'x' on a selected app opens delete dialog.
func TestDeleteKeyboardTrigger(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate random apps
		numApps := rapid.IntRange(1, 10).Draw(t, "numApps")
		apps := make([]api.App, numApps)
		for i := 0; i < numApps; i++ {
			apps[i] = api.App{
				ID:     rapid.StringMatching(`[a-f0-9]{8}`).Draw(t, "appID"),
				Name:   rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName"),
				Status: api.AppStatusRunning,
			}
		}

		// Select a random app
		selectedIdx := rapid.IntRange(0, numApps-1).Draw(t, "selectedIdx")

		// Create a model on the dashboard
		model := NewModel(nil)
		model.viewState = ViewDashboard
		model.overlay = OverlayNone
		model.dashboard.SetApps(apps)
		model.dashboard.SetCursor(selectedIdx)

		// Send 'x' key to the dashboard
		xKeyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}}

		// Forward to dashboard to get the openDeleteAppDialogMsg
		dashModel, cmd := model.dashboard.Update(xKeyMsg)
		model.dashboard = dashModel.(DashboardModel)

		// Execute the command to get the message
		if cmd == nil {
			t.Fatal("pressing 'x' should return a command")
		}
		msg := cmd()

		// Verify the message is openDeleteAppDialogMsg with correct app name
		deleteMsg, ok := msg.(openDeleteAppDialogMsg)
		if !ok {
			t.Fatalf("pressing 'x' should return openDeleteAppDialogMsg, got %T", msg)
		}

		expectedAppName := apps[selectedIdx].Name
		if deleteMsg.appName != expectedAppName {
			t.Fatalf("delete dialog should be for app %q, got %q", expectedAppName, deleteMsg.appName)
		}

		// Now send the message to the main model
		newModel, _ := model.Update(msg)
		updatedModel := newModel.(Model)

		// Verify overlay is now OverlayDeleteApp
		if updatedModel.GetOverlay() != OverlayDeleteApp {
			t.Fatalf("overlay should be OverlayDeleteApp after pressing 'x', got %v", updatedModel.GetOverlay())
		}

		// Verify pending delete app is set
		if updatedModel.GetPendingDeleteApp() != expectedAppName {
			t.Fatalf("pending delete app should be %q, got %q", expectedAppName, updatedModel.GetPendingDeleteApp())
		}
	})
}


// **Feature: tui-full-features, Property 6: Deploy Form Keyboard Trigger**
// **Validates: Requirements 3.1**
// For any dashboard state with an app selected, pressing 'd' SHALL transition
// the overlay state to show the deployment form.
func TestDeployFormKeyboardTrigger(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random number of apps (1-10, need at least one app)
		numApps := rapid.IntRange(1, 10).Draw(t, "numApps")
		apps := make([]api.App, numApps)
		for i := 0; i < numApps; i++ {
			apps[i] = api.App{
				ID:     rapid.StringMatching(`[a-f0-9]{8}`).Draw(t, "appID"),
				Name:   rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName"),
				Status: api.AppStatusRunning,
			}
		}

		// Select a random app
		selectedIdx := rapid.IntRange(0, numApps-1).Draw(t, "selectedIdx")

		// Create a model on the dashboard with no overlay
		model := NewModel(nil)
		model.viewState = ViewDashboard
		model.overlay = OverlayNone
		model.dashboard.SetApps(apps)
		model.dashboard.SetCursor(selectedIdx)

		// Verify no overlay is active initially
		if model.GetOverlay() != OverlayNone {
			t.Fatal("overlay should be OverlayNone initially")
		}

		// Send 'd' key to the dashboard
		dKeyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}}

		// Forward to dashboard to get the openDeployFormMsg
		dashModel, cmd := model.dashboard.Update(dKeyMsg)
		model.dashboard = dashModel.(DashboardModel)

		// Execute the command to get the message
		if cmd == nil {
			t.Fatal("pressing 'd' should return a command")
		}
		msg := cmd()

		// Verify the message is openDeployFormMsg with correct app name
		deployMsg, ok := msg.(openDeployFormMsg)
		if !ok {
			t.Fatalf("pressing 'd' should return openDeployFormMsg, got %T", msg)
		}

		expectedAppName := apps[selectedIdx].Name
		if deployMsg.appName != expectedAppName {
			t.Fatalf("deploy form should be for app %q, got %q", expectedAppName, deployMsg.appName)
		}

		// Now send the message to the main model
		newModel, _ := model.Update(msg)
		updatedModel := newModel.(Model)

		// Verify overlay is now OverlayDeploy
		if updatedModel.GetOverlay() != OverlayDeploy {
			t.Fatalf("overlay should be OverlayDeploy after pressing 'd', got %v", updatedModel.GetOverlay())
		}

		// Verify the pending deploy app is set
		if updatedModel.GetPendingDeployApp() != expectedAppName {
			t.Fatalf("pending deploy app should be %q, got %q", expectedAppName, updatedModel.GetPendingDeployApp())
		}

		// Verify the form has the correct title
		form := updatedModel.GetForm()
		expectedTitle := "Deploy " + expectedAppName
		if form.Title != expectedTitle {
			t.Fatalf("form title should be %q, got %q", expectedTitle, form.Title)
		}

		// Verify form has Build Type field
		if len(form.Fields) != 1 {
			t.Fatalf("form should have 1 field, got %d", len(form.Fields))
		}

		if form.Fields[0].Label != "Build Type" {
			t.Fatalf("first field should be 'Build Type', got %q", form.Fields[0].Label)
		}
	})
}

// TestDeployFormNotShownWithNoApps verifies that pressing 'd' with no apps does nothing.
func TestDeployFormNotShownWithNoApps(t *testing.T) {
	// Create a model on the dashboard with no apps
	model := NewModel(nil)
	model.viewState = ViewDashboard
	model.overlay = OverlayNone
	model.dashboard.SetApps([]api.App{})

	// Send 'd' key to the dashboard
	dKeyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}}

	// Forward to dashboard
	dashModel, cmd := model.dashboard.Update(dKeyMsg)
	model.dashboard = dashModel.(DashboardModel)

	// Should not return a command when no apps
	if cmd != nil {
		t.Fatal("pressing 'd' with no apps should not return a command")
	}

	// Overlay should still be none
	if model.GetOverlay() != OverlayNone {
		t.Fatalf("overlay should still be OverlayNone, got %v", model.GetOverlay())
	}
}


// **Feature: tui-full-features, Property 7: Successful Deployment Shows URL**
// **Validates: Requirements 3.5**
// For any deployment result with status "succeeded" and a non-empty URL,
// the rendered output SHALL contain the deployment URL.
func TestSuccessfulDeploymentShowsURL(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Generate a random URL
		urlPath := rapid.StringMatching(`[a-z0-9-]{3,10}`).Draw(t, "urlPath")
		deploymentURL := "https://" + urlPath + ".narvana.app"

		// Create a model
		model := NewModel(nil)
		model.viewState = ViewDashboard
		model.overlay = OverlayNone

		// Send a deployStatusMsg with succeeded status and URL
		statusMsg := deployStatusMsg{
			status:  api.DeployStatusSucceeded,
			url:     deploymentURL,
			errMsg:  "",
			appName: appName,
		}

		newModel, _ := model.Update(statusMsg)
		updatedModel := newModel.(Model)

		// Verify toast is visible
		toast := updatedModel.GetToast()
		if !toast.IsVisible() {
			t.Fatal("toast should be visible after successful deployment")
		}

		// Verify toast is success type
		if toast.GetType() != ToastSuccess {
			t.Fatalf("toast should be success type, got %v", toast.GetType())
		}

		// Verify toast message contains the URL
		if !containsString(toast.GetMessage(), deploymentURL) {
			t.Fatalf("toast message should contain URL %q, got %q", deploymentURL, toast.GetMessage())
		}
	})
}

// TestSuccessfulDeploymentWithoutURL verifies deployment success without URL still shows success.
func TestSuccessfulDeploymentWithoutURL(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Create a model
		model := NewModel(nil)
		model.viewState = ViewDashboard
		model.overlay = OverlayNone

		// Send a deployStatusMsg with succeeded status but no URL
		statusMsg := deployStatusMsg{
			status:  api.DeployStatusSucceeded,
			url:     "",
			errMsg:  "",
			appName: appName,
		}

		newModel, _ := model.Update(statusMsg)
		updatedModel := newModel.(Model)

		// Verify toast is visible
		toast := updatedModel.GetToast()
		if !toast.IsVisible() {
			t.Fatal("toast should be visible after successful deployment")
		}

		// Verify toast is success type
		if toast.GetType() != ToastSuccess {
			t.Fatalf("toast should be success type, got %v", toast.GetType())
		}

		// Verify toast message contains "succeeded"
		if !containsString(toast.GetMessage(), "succeeded") {
			t.Fatalf("toast message should contain 'succeeded', got %q", toast.GetMessage())
		}
	})
}

// **Feature: tui-full-features, Property 8: Failed Deployment Shows Error**
// **Validates: Requirements 3.6**
// For any deployment result with status "failed" and a non-empty error,
// the rendered output SHALL contain the error message.
func TestFailedDeploymentShowsError(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Generate a random error message
		errorMsg := rapid.StringMatching(`[a-zA-Z ]{5,30}`).Draw(t, "errorMsg")

		// Create a model
		model := NewModel(nil)
		model.viewState = ViewDashboard
		model.overlay = OverlayNone

		// Send a deployStatusMsg with failed status and error
		statusMsg := deployStatusMsg{
			status:  api.DeployStatusFailed,
			url:     "",
			errMsg:  errorMsg,
			appName: appName,
		}

		newModel, _ := model.Update(statusMsg)
		updatedModel := newModel.(Model)

		// Verify toast is visible
		toast := updatedModel.GetToast()
		if !toast.IsVisible() {
			t.Fatal("toast should be visible after failed deployment")
		}

		// Verify toast is error type
		if toast.GetType() != ToastError {
			t.Fatalf("toast should be error type, got %v", toast.GetType())
		}

		// Verify toast message contains the error message
		if !containsString(toast.GetMessage(), errorMsg) {
			t.Fatalf("toast message should contain error %q, got %q", errorMsg, toast.GetMessage())
		}
	})
}

// TestFailedDeploymentWithoutError verifies deployment failure without error still shows failure.
func TestFailedDeploymentWithoutError(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Create a model
		model := NewModel(nil)
		model.viewState = ViewDashboard
		model.overlay = OverlayNone

		// Send a deployStatusMsg with failed status but no error message
		statusMsg := deployStatusMsg{
			status:  api.DeployStatusFailed,
			url:     "",
			errMsg:  "",
			appName: appName,
		}

		newModel, _ := model.Update(statusMsg)
		updatedModel := newModel.(Model)

		// Verify toast is visible
		toast := updatedModel.GetToast()
		if !toast.IsVisible() {
			t.Fatal("toast should be visible after failed deployment")
		}

		// Verify toast is error type
		if toast.GetType() != ToastError {
			t.Fatalf("toast should be error type, got %v", toast.GetType())
		}

		// Verify toast message contains "failed"
		if !containsString(toast.GetMessage(), "failed") {
			t.Fatalf("toast message should contain 'failed', got %q", toast.GetMessage())
		}
	})
}

// TestDeployErrorMsgShowsError verifies that deployErrorMsg shows error toast.
func TestDeployErrorMsgShowsError(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Generate a random error message
		errorMsg := rapid.StringMatching(`[a-zA-Z ]{5,30}`).Draw(t, "errorMsg")

		// Create a model
		model := NewModel(nil)
		model.viewState = ViewDashboard
		model.overlay = OverlayNone
		model.loading = true

		// Send a deployErrorMsg
		errMsg := deployErrorMsg{
			err:     &api.CLIError{Code: api.ErrInternal, Message: errorMsg},
			appName: appName,
		}

		newModel, _ := model.Update(errMsg)
		updatedModel := newModel.(Model)

		// Verify loading is false
		if updatedModel.IsLoading() {
			t.Fatal("loading should be false after deploy error")
		}

		// Verify toast is visible
		toast := updatedModel.GetToast()
		if !toast.IsVisible() {
			t.Fatal("toast should be visible after deploy error")
		}

		// Verify toast is error type
		if toast.GetType() != ToastError {
			t.Fatalf("toast should be error type, got %v", toast.GetType())
		}

		// Verify toast message contains the error
		if !containsString(toast.GetMessage(), errorMsg) {
			t.Fatalf("toast message should contain error %q, got %q", errorMsg, toast.GetMessage())
		}
	})
}

// TestDeployStartedMsgShowsInfo verifies that deployStartedMsg shows info toast.
func TestDeployStartedMsgShowsInfo(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Create a model
		model := NewModel(nil)
		model.viewState = ViewDashboard
		model.overlay = OverlayNone
		model.loading = true
		model.pendingDeployApp = appName

		// Send a deployStartedMsg
		startedMsg := deployStartedMsg{
			deployment: &api.Deployment{
				ID:      "deploy-123",
				AppName: appName,
				Status:  api.DeployStatusPending,
			},
			appName: appName,
		}

		newModel, _ := model.Update(startedMsg)
		updatedModel := newModel.(Model)

		// Verify loading is false
		if updatedModel.IsLoading() {
			t.Fatal("loading should be false after deploy started")
		}

		// Verify pending deploy app is cleared
		if updatedModel.GetPendingDeployApp() != "" {
			t.Fatalf("pending deploy app should be cleared, got %q", updatedModel.GetPendingDeployApp())
		}

		// Verify toast is visible
		toast := updatedModel.GetToast()
		if !toast.IsVisible() {
			t.Fatal("toast should be visible after deploy started")
		}

		// Verify toast is info type
		if toast.GetType() != ToastInfo {
			t.Fatalf("toast should be info type, got %v", toast.GetType())
		}

		// Verify toast message contains deployment started info
		// The actual message is "Deployment started - viewing logs..." which doesn't include app name
		if !containsString(toast.GetMessage(), "Deployment started") {
			t.Fatalf("toast message should contain 'Deployment started', got %q", toast.GetMessage())
		}
	})
}
