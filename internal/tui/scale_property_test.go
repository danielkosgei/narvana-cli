package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/narvanalabs/narvana-cli/internal/api"
	"pgregory.net/rapid"
)

// **Feature: tui-full-features, Property 10: Scale Input Shows Current Count**
// **Validates: Requirements 5.2**
// For any service with a known replica count, the scaling input SHALL display
// the current replica count.
func TestScaleInputShowsCurrentCount(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random service name
		serviceName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "serviceName")

		// Generate a random replica count (0-100)
		currentReplicas := rapid.IntRange(0, 100).Draw(t, "currentReplicas")

		// Create a scale service form
		form := NewScaleServiceForm(serviceName, currentReplicas)

		// Verify the form title contains the service name
		if !strings.Contains(form.Title, serviceName) {
			t.Fatalf("form title should contain service name %q, got %q", serviceName, form.Title)
		}

		// Verify the form has a Replicas field
		if len(form.Fields) != 1 {
			t.Fatalf("form should have 1 field, got %d", len(form.Fields))
		}

		if form.Fields[0].Label != "Replicas" {
			t.Fatalf("field label should be 'Replicas', got %q", form.Fields[0].Label)
		}

		// Verify the current replica count is shown as the default value
		expectedValue := fmt.Sprintf("%d", currentReplicas)
		actualValue := form.Fields[0].Value
		if actualValue != expectedValue {
			t.Fatalf("form should show current replica count %q, got %q", expectedValue, actualValue)
		}

		// Verify the rendered view contains the current replica count
		view := form.View()
		if !strings.Contains(view, expectedValue) {
			t.Fatalf("form view should contain current replica count %q", expectedValue)
		}
	})
}

// TestScaleKeyboardTrigger verifies that pressing 's' on a selected service opens scale form.
func TestScaleKeyboardTrigger(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Generate random services
		numServices := rapid.IntRange(1, 10).Draw(t, "numServices")
		services := make([]api.Service, numServices)
		for i := 0; i < numServices; i++ {
			services[i] = api.Service{
				Name:          rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "serviceName"),
				AppName:       appName,
				Status:        api.ServiceStatusRunning,
				Replicas:      rapid.IntRange(1, 10).Draw(t, "replicas"),
				ReadyReplicas: rapid.IntRange(0, 10).Draw(t, "readyReplicas"),
				ResourceTier:  "standard",
			}
		}

		// Select a random service
		selectedIdx := rapid.IntRange(0, numServices-1).Draw(t, "selectedIdx")

		// Create an app detail model with services
		app := &api.App{
			ID:     "test-app-id",
			Name:   appName,
			Status: api.AppStatusRunning,
		}
		appDetail := NewAppDetail(app, nil)
		appDetail.SetServices(services)
		appDetail.SetCursor(selectedIdx)

		// Send 's' key to the app detail
		sKeyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}}

		// Forward to app detail to get the openScaleServiceFormMsg
		_, cmd := appDetail.Update(sKeyMsg)

		// Execute the command to get the message
		if cmd == nil {
			t.Fatal("pressing 's' should return a command")
		}
		msg := cmd()

		// Verify the message is openScaleServiceFormMsg with correct info
		scaleMsg, ok := msg.(openScaleServiceFormMsg)
		if !ok {
			t.Fatalf("pressing 's' should return openScaleServiceFormMsg, got %T", msg)
		}

		expectedServiceName := services[selectedIdx].Name
		expectedReplicas := services[selectedIdx].Replicas

		if scaleMsg.appName != appName {
			t.Fatalf("scale form should be for app %q, got %q", appName, scaleMsg.appName)
		}

		if scaleMsg.serviceName != expectedServiceName {
			t.Fatalf("scale form should be for service %q, got %q", expectedServiceName, scaleMsg.serviceName)
		}

		if scaleMsg.replicas != expectedReplicas {
			t.Fatalf("scale form should show %d replicas, got %d", expectedReplicas, scaleMsg.replicas)
		}

		// Now send the message to the main model
		model := NewModel(nil)
		model.viewState = ViewAppDetail
		model.appDetail = appDetail
		model.overlay = OverlayNone

		newModel, _ := model.Update(msg)
		updatedModel := newModel.(Model)

		// Verify overlay is now OverlayScale
		if updatedModel.GetOverlay() != OverlayScale {
			t.Fatalf("overlay should be OverlayScale after pressing 's', got %v", updatedModel.GetOverlay())
		}

		// Verify the pending scale info is set
		if updatedModel.GetPendingScaleApp() != appName {
			t.Fatalf("pending scale app should be %q, got %q", appName, updatedModel.GetPendingScaleApp())
		}

		if updatedModel.GetPendingScaleService() != expectedServiceName {
			t.Fatalf("pending scale service should be %q, got %q", expectedServiceName, updatedModel.GetPendingScaleService())
		}

		if updatedModel.GetPendingScaleReplicas() != expectedReplicas {
			t.Fatalf("pending scale replicas should be %d, got %d", expectedReplicas, updatedModel.GetPendingScaleReplicas())
		}

		// Verify the form has the correct title
		form := updatedModel.GetForm()
		expectedTitle := "Scale " + expectedServiceName
		if form.Title != expectedTitle {
			t.Fatalf("form title should be %q, got %q", expectedTitle, form.Title)
		}
	})
}

// TestScaleNotShownWithNoServices verifies that pressing 's' with no services does nothing.
func TestScaleNotShownWithNoServices(t *testing.T) {
	// Create an app detail model with no services
	app := &api.App{
		ID:     "test-app-id",
		Name:   "test-app",
		Status: api.AppStatusRunning,
	}
	appDetail := NewAppDetail(app, nil)
	appDetail.SetServices([]api.Service{})

	// Send 's' key to the app detail
	sKeyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}}

	// Forward to app detail
	_, cmd := appDetail.Update(sKeyMsg)

	// Should not return a command when no services
	if cmd != nil {
		t.Fatal("pressing 's' with no services should not return a command")
	}
}


// **Feature: tui-full-features, Property 11: Invalid Replica Count Shows Error**
// **Validates: Requirements 5.5**
// For any replica count input that is negative or non-numeric, the validation
// SHALL return an error.
func TestInvalidReplicaCountShowsError(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate invalid replica count inputs using various strategies
		invalidType := rapid.IntRange(0, 3).Draw(t, "invalidType")

		var invalidInput string
		switch invalidType {
		case 0:
			// Negative number
			negNum := rapid.IntRange(-1000, -1).Draw(t, "negativeNumber")
			invalidInput = fmt.Sprintf("%d", negNum)
		case 1:
			// Non-numeric string (letters)
			invalidInput = rapid.StringMatching(`[a-zA-Z]{1,10}`).Draw(t, "letters")
		case 2:
			// Mixed alphanumeric
			invalidInput = rapid.StringMatching(`[a-z0-9]{2,10}`).Draw(t, "mixed")
			// Ensure it's not a valid number
			if _, err := fmt.Sscanf(invalidInput, "%d", new(int)); err == nil {
				invalidInput = "abc" + invalidInput
			}
		case 3:
			// Special characters
			invalidInput = rapid.StringMatching(`[!@#$%^&*()]{1,5}`).Draw(t, "special")
		}

		// Validate the replica count
		err := ValidateReplicaCount(invalidInput)

		// The validation should return an error for invalid inputs
		if err == nil {
			t.Fatalf("ValidateReplicaCount(%q) should return an error for invalid input, but got nil", invalidInput)
		}
	})
}

// TestValidReplicaCountAccepted verifies that valid replica counts are accepted.
func TestValidReplicaCountAccepted(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate valid replica counts (non-negative integers)
		validReplicas := rapid.IntRange(0, 1000).Draw(t, "validReplicas")
		validInput := fmt.Sprintf("%d", validReplicas)

		// Validate the replica count
		err := ValidateReplicaCount(validInput)

		// The validation should accept valid inputs
		if err != nil {
			t.Fatalf("ValidateReplicaCount(%q) should accept valid input, but got error: %v", validInput, err)
		}
	})
}

// TestScaleFormValidationRejectsInvalid verifies that the scale form rejects invalid inputs.
func TestScaleFormValidationRejectsInvalid(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random service name
		serviceName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "serviceName")

		// Generate a random current replica count
		currentReplicas := rapid.IntRange(1, 10).Draw(t, "currentReplicas")

		// Create a scale service form
		form := NewScaleServiceForm(serviceName, currentReplicas)

		// Generate an invalid replica count
		invalidType := rapid.IntRange(0, 2).Draw(t, "invalidType")
		var invalidInput string
		switch invalidType {
		case 0:
			// Negative number
			negNum := rapid.IntRange(-100, -1).Draw(t, "negativeNumber")
			invalidInput = fmt.Sprintf("%d", negNum)
		case 1:
			// Non-numeric string
			invalidInput = rapid.StringMatching(`[a-zA-Z]{1,5}`).Draw(t, "letters")
		case 2:
			// Empty string
			invalidInput = ""
		}

		// Set the invalid value in the form field
		form.Fields[0].input.SetValue(invalidInput)

		// Validate the form
		err := form.Validate()

		// The validation should return an error
		if err == nil {
			t.Fatalf("form validation should reject invalid input %q, but got nil", invalidInput)
		}
	})
}


// TestRestartKeyboardTrigger verifies that pressing 'R' on a selected service opens restart confirmation.
func TestRestartKeyboardTrigger(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random app name
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Generate random services
		numServices := rapid.IntRange(1, 10).Draw(t, "numServices")
		services := make([]api.Service, numServices)
		for i := 0; i < numServices; i++ {
			services[i] = api.Service{
				Name:          rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "serviceName"),
				AppName:       appName,
				Status:        api.ServiceStatusRunning,
				Replicas:      rapid.IntRange(1, 10).Draw(t, "replicas"),
				ReadyReplicas: rapid.IntRange(0, 10).Draw(t, "readyReplicas"),
				ResourceTier:  "standard",
			}
		}

		// Select a random service
		selectedIdx := rapid.IntRange(0, numServices-1).Draw(t, "selectedIdx")

		// Create an app detail model with services
		app := &api.App{
			ID:     "test-app-id",
			Name:   appName,
			Status: api.AppStatusRunning,
		}
		appDetail := NewAppDetail(app, nil)
		appDetail.SetServices(services)
		appDetail.SetCursor(selectedIdx)

		// Send 'R' key (shift+r) to the app detail
		rKeyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}}

		// Forward to app detail to get the openRestartServiceDialogMsg
		_, cmd := appDetail.Update(rKeyMsg)

		// Execute the command to get the message
		if cmd == nil {
			t.Fatal("pressing 'R' should return a command")
		}
		msg := cmd()

		// Verify the message is openRestartServiceDialogMsg with correct info
		restartMsg, ok := msg.(openRestartServiceDialogMsg)
		if !ok {
			t.Fatalf("pressing 'R' should return openRestartServiceDialogMsg, got %T", msg)
		}

		expectedServiceName := services[selectedIdx].Name

		if restartMsg.appName != appName {
			t.Fatalf("restart dialog should be for app %q, got %q", appName, restartMsg.appName)
		}

		if restartMsg.serviceName != expectedServiceName {
			t.Fatalf("restart dialog should be for service %q, got %q", expectedServiceName, restartMsg.serviceName)
		}

		// Now send the message to the main model
		model := NewModel(nil)
		model.viewState = ViewAppDetail
		model.appDetail = appDetail
		model.overlay = OverlayNone

		newModel, _ := model.Update(msg)
		updatedModel := newModel.(Model)

		// Verify overlay is now OverlayRestartConfirm
		if updatedModel.GetOverlay() != OverlayRestartConfirm {
			t.Fatalf("overlay should be OverlayRestartConfirm after pressing 'R', got %v", updatedModel.GetOverlay())
		}

		// Verify the pending restart info is set
		if updatedModel.GetPendingRestartApp() != appName {
			t.Fatalf("pending restart app should be %q, got %q", appName, updatedModel.GetPendingRestartApp())
		}

		if updatedModel.GetPendingRestartService() != expectedServiceName {
			t.Fatalf("pending restart service should be %q, got %q", expectedServiceName, updatedModel.GetPendingRestartService())
		}

		// Verify the dialog has the correct message
		dialog := updatedModel.GetDialog()
		if !strings.Contains(dialog.GetMessage(), expectedServiceName) {
			t.Fatalf("dialog message should contain service name %q, got %q", expectedServiceName, dialog.GetMessage())
		}
	})
}

// TestRestartNotShownWithNoServices verifies that pressing 'R' with no services does nothing.
func TestRestartNotShownWithNoServices(t *testing.T) {
	// Create an app detail model with no services
	app := &api.App{
		ID:     "test-app-id",
		Name:   "test-app",
		Status: api.AppStatusRunning,
	}
	appDetail := NewAppDetail(app, nil)
	appDetail.SetServices([]api.Service{})

	// Send 'R' key to the app detail
	rKeyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}}

	// Forward to app detail
	_, cmd := appDetail.Update(rKeyMsg)

	// Should not return a command when no services
	if cmd != nil {
		t.Fatal("pressing 'R' with no services should not return a command")
	}
}

// TestRestartConfirmTriggersAPI verifies that confirming restart triggers the API call.
func TestRestartConfirmTriggersAPI(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate random app and service names
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")
		serviceName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "serviceName")

		// Create a model with the restart dialog overlay active
		model := NewModel(nil)
		model.viewState = ViewAppDetail
		model.overlay = OverlayRestartConfirm
		model.pendingRestartApp = appName
		model.pendingRestartService = serviceName
		model.dialog = NewConfirmDialog(
			"Restart Service",
			"Are you sure you want to restart '"+serviceName+"'?",
		)

		// Verify the pending restart info is set
		if model.GetPendingRestartApp() != appName {
			t.Fatalf("pending restart app should be %q, got %q", appName, model.GetPendingRestartApp())
		}

		if model.GetPendingRestartService() != serviceName {
			t.Fatalf("pending restart service should be %q, got %q", serviceName, model.GetPendingRestartService())
		}

		// Send 'y' key to confirm the dialog
		confirmMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}}
		newModel, cmd := model.Update(confirmMsg)
		updatedModel := newModel.(Model)

		// Verify overlay is showing loading indicator after confirmation
		if updatedModel.GetOverlay() != OverlayLoading {
			t.Fatalf("overlay should be OverlayLoading after confirmation, got %v", updatedModel.GetOverlay())
		}

		// Verify a command was returned (the restart API call)
		if cmd == nil {
			t.Fatal("confirming restart should return a command to call the API")
		}

		// Execute the command - it should return a restart-related message
		msg := cmd()

		// Helper function to check if a message is a restart-related message
		foundRestartMsg := false
		var checkMsg func(m tea.Msg) bool
		checkMsg = func(m tea.Msg) bool {
			switch dm := m.(type) {
			case serviceRestartErrorMsg:
				if dm.appName != appName || dm.serviceName != serviceName {
					t.Fatalf("restart error message should contain app %q and service %q", appName, serviceName)
				}
				return true
			case serviceRestartedMsg:
				if dm.appName != appName || dm.serviceName != serviceName {
					t.Fatalf("restart success message should contain app %q and service %q", appName, serviceName)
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

		foundRestartMsg = checkMsg(msg)
		if !foundRestartMsg {
			t.Fatalf("confirming restart should trigger restart API command")
		}
	})
}

// TestRestartCancelDoesNotTriggerAPI verifies that cancelling restart does not trigger API.
func TestRestartCancelDoesNotTriggerAPI(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate random app and service names
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")
		serviceName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "serviceName")

		// Create a model with the restart dialog overlay active
		model := NewModel(nil)
		model.viewState = ViewAppDetail
		model.overlay = OverlayRestartConfirm
		model.pendingRestartApp = appName
		model.pendingRestartService = serviceName
		model.dialog = NewConfirmDialog(
			"Restart Service",
			"Are you sure you want to restart '"+serviceName+"'?",
		)

		// Send 'n' key to cancel the dialog
		cancelMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}}
		newModel, cmd := model.Update(cancelMsg)
		updatedModel := newModel.(Model)

		// Verify overlay is closed after cancellation
		if updatedModel.GetOverlay() != OverlayNone {
			t.Fatalf("overlay should be OverlayNone after cancellation, got %v", updatedModel.GetOverlay())
		}

		// Verify pending restart info is cleared
		if updatedModel.GetPendingRestartApp() != "" {
			t.Fatalf("pending restart app should be cleared after cancellation, got %q", updatedModel.GetPendingRestartApp())
		}

		if updatedModel.GetPendingRestartService() != "" {
			t.Fatalf("pending restart service should be cleared after cancellation, got %q", updatedModel.GetPendingRestartService())
		}

		// Verify no restart command was returned
		if cmd != nil {
			msg := cmd()
			// The only command should be DialogCancelledMsg, not a restart command
			if _, ok := msg.(serviceRestartedMsg); ok {
				t.Fatal("cancelling restart should not trigger restart API")
			}
			if _, ok := msg.(serviceRestartErrorMsg); ok {
				t.Fatal("cancelling restart should not trigger restart API")
			}
		}
	})
}
