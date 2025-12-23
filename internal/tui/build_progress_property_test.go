package tui

import (
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"
)

// **Feature: tui-api-alignment, Property 17: Build Progress Phase Ordering**
// **Validates: Requirements 7.2**
// For any build progress updates, phases SHALL be displayed in order:
// detecting → generating → calculating_hash → building → pushing → completed/failed.
func TestBuildProgressPhaseOrdering(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate random build ID and service name
		buildID := rapid.StringMatching(`[a-z0-9-]+`).Draw(t, "buildID")
		serviceName := rapid.StringMatching(`[a-z][a-z0-9-]*`).Draw(t, "serviceName")
		buildStrategy := rapid.SampledFrom([]string{
			"flake", "auto-go", "auto-rust", "auto-node", "auto-python",
			"dockerfile", "nixpacks", "auto",
		}).Draw(t, "buildStrategy")

		// Create build progress model
		model := NewBuildProgressModel(buildID, serviceName, buildStrategy)

		// Verify initial phases are in correct order
		phases := model.GetPhases()
		if len(phases) != len(PhaseOrder)-1 { // Exclude "completed" from display
			t.Fatalf("Expected %d phases, got %d", len(PhaseOrder)-1, len(phases))
		}

		// Verify phases are in canonical order
		for i, phase := range phases {
			expectedPhase := PhaseOrder[i]
			if phase.Phase != expectedPhase {
				t.Fatalf("Phase %d: expected %s, got %s", i, expectedPhase, phase.Phase)
			}
		}

		// Verify all phases start as pending
		for i, phase := range phases {
			if phase.Status != PhaseStatusPending {
				t.Fatalf("Phase %d (%s): expected status pending, got %s",
					i, phase.Phase, phase.Status)
			}
		}

		// Simulate advancing through phases and verify ordering is maintained
		targetPhaseIdx := rapid.IntRange(0, len(PhaseOrder)-2).Draw(t, "targetPhaseIdx")
		targetPhase := PhaseOrder[targetPhaseIdx]

		model.AdvanceToPhase(targetPhase)

		// Verify phases before target are completed
		for i := 0; i < targetPhaseIdx; i++ {
			if model.phases[i].Status != PhaseStatusCompleted {
				t.Fatalf("Phase %d (%s): expected completed, got %s",
					i, model.phases[i].Phase, model.phases[i].Status)
			}
		}

		// Verify target phase is running
		if model.phases[targetPhaseIdx].Status != PhaseStatusRunning {
			t.Fatalf("Target phase %d (%s): expected running, got %s",
				targetPhaseIdx, model.phases[targetPhaseIdx].Phase,
				model.phases[targetPhaseIdx].Status)
		}

		// Verify phases after target are pending
		for i := targetPhaseIdx + 1; i < len(model.phases); i++ {
			if model.phases[i].Status != PhaseStatusPending {
				t.Fatalf("Phase %d (%s): expected pending, got %s",
					i, model.phases[i].Phase, model.phases[i].Status)
			}
		}

		// Verify View() renders phases in correct order
		view := model.View()

		// Find positions of phase names in the view
		phasePositions := make([]int, len(phases))
		for i, phase := range phases {
			phaseName := model.formatPhaseName(phase.Phase)
			pos := strings.Index(view, phaseName)
			if pos == -1 {
				t.Fatalf("Phase %s not found in view", phaseName)
			}
			phasePositions[i] = pos
		}

		// Verify phases appear in order (each position should be greater than previous)
		for i := 1; i < len(phasePositions); i++ {
			if phasePositions[i] <= phasePositions[i-1] {
				t.Fatalf("Phase ordering violated: %s (pos %d) should appear after %s (pos %d)",
					model.formatPhaseName(phases[i].Phase), phasePositions[i],
					model.formatPhaseName(phases[i-1].Phase), phasePositions[i-1])
			}
		}
	})
}

// TestPhaseOrderingHelpers tests the phase ordering helper functions.
func TestPhaseOrderingHelpers(t *testing.T) {
	t.Run("GetPhaseIndex returns correct indices", func(t *testing.T) {
		for i, phase := range PhaseOrder {
			idx := GetPhaseIndex(phase)
			if idx != i {
				t.Errorf("GetPhaseIndex(%s): expected %d, got %d", phase, i, idx)
			}
		}
	})

	t.Run("GetPhaseIndex returns -1 for unknown phase", func(t *testing.T) {
		idx := GetPhaseIndex(PhaseFailed)
		if idx != -1 {
			t.Errorf("GetPhaseIndex(PhaseFailed): expected -1, got %d", idx)
		}

		idx = GetPhaseIndex(BuildPhase("unknown"))
		if idx != -1 {
			t.Errorf("GetPhaseIndex(unknown): expected -1, got %d", idx)
		}
	})

	t.Run("IsPhaseAfter works correctly", func(t *testing.T) {
		// Building comes after Detecting
		if !IsPhaseAfter(PhaseBuilding, PhaseDetecting) {
			t.Error("Building should be after Detecting")
		}

		// Detecting does not come after Building
		if IsPhaseAfter(PhaseDetecting, PhaseBuilding) {
			t.Error("Detecting should not be after Building")
		}

		// Same phase is not after itself
		if IsPhaseAfter(PhaseBuilding, PhaseBuilding) {
			t.Error("Phase should not be after itself")
		}

		// Failed phase returns false (not in order)
		if IsPhaseAfter(PhaseFailed, PhaseDetecting) {
			t.Error("Failed phase should return false")
		}
	})
}

// TestBuildProgressModelBasics tests basic model functionality.
func TestBuildProgressModelBasics(t *testing.T) {
	t.Run("NewBuildProgressModel initializes correctly", func(t *testing.T) {
		model := NewBuildProgressModel("build-123", "api-service", "auto-go")

		if model.GetBuildID() != "build-123" {
			t.Errorf("BuildID: expected build-123, got %s", model.GetBuildID())
		}
		if model.GetServiceName() != "api-service" {
			t.Errorf("ServiceName: expected api-service, got %s", model.GetServiceName())
		}
		if model.GetBuildStrategy() != "auto-go" {
			t.Errorf("BuildStrategy: expected auto-go, got %s", model.GetBuildStrategy())
		}
		if model.IsShowingLogs() {
			t.Error("Logs should not be showing initially")
		}
		if model.IsCancelled() {
			t.Error("Build should not be cancelled initially")
		}
		if model.GetError() != nil {
			t.Error("Error should be nil initially")
		}
	})

	t.Run("SetProgress updates progress", func(t *testing.T) {
		model := NewBuildProgressModel("build-123", "api", "auto-go")
		progress := &BuildProgress{
			Phase:         PhaseBuilding,
			Percent:       50,
			Message:       "Building...",
			ElapsedTime:   30 * time.Second,
			EstimatedTime: 60 * time.Second,
		}
		model.SetProgress(progress)

		if model.GetProgress() != progress {
			t.Error("Progress was not set correctly")
		}
	})

	t.Run("AddLog adds log messages", func(t *testing.T) {
		model := NewBuildProgressModel("build-123", "api", "auto-go")
		model.AddLog("Log message 1")
		model.AddLog("Log message 2")

		logs := model.GetLogs()
		if len(logs) != 2 {
			t.Errorf("Expected 2 logs, got %d", len(logs))
		}
		if logs[0] != "Log message 1" {
			t.Errorf("First log: expected 'Log message 1', got %s", logs[0])
		}
	})

	t.Run("AddLog limits to 100 messages", func(t *testing.T) {
		model := NewBuildProgressModel("build-123", "api", "auto-go")
		for i := 0; i < 150; i++ {
			model.AddLog("Log message")
		}

		logs := model.GetLogs()
		if len(logs) != 100 {
			t.Errorf("Expected 100 logs (limit), got %d", len(logs))
		}
	})

	t.Run("MarkAllCompleted marks all phases", func(t *testing.T) {
		model := NewBuildProgressModel("build-123", "api", "auto-go")
		model.MarkAllCompleted()

		for _, phase := range model.GetPhases() {
			if phase.Status != PhaseStatusCompleted {
				t.Errorf("Phase %s: expected completed, got %s", phase.Phase, phase.Status)
			}
		}
	})

	t.Run("MarkFailed marks running phase as failed", func(t *testing.T) {
		model := NewBuildProgressModel("build-123", "api", "auto-go")
		model.AdvanceToPhase(PhaseBuilding)
		model.MarkFailed("Build error occurred")

		// Find the building phase
		var buildingPhase *BuildPhaseStatus
		for i := range model.phases {
			if model.phases[i].Phase == PhaseBuilding {
				buildingPhase = &model.phases[i]
				break
			}
		}

		if buildingPhase == nil {
			t.Fatal("Building phase not found")
		}
		if buildingPhase.Status != PhaseStatusFailed {
			t.Errorf("Building phase: expected failed, got %s", buildingPhase.Status)
		}
		if model.GetError() == nil {
			t.Error("Error should be set after MarkFailed")
		}
	})
}

// TestBuildProgressViewRendering tests the View() method.
func TestBuildProgressViewRendering(t *testing.T) {
	t.Run("renders title with service name", func(t *testing.T) {
		model := NewBuildProgressModel("build-123", "my-service", "auto-go")
		view := model.View()

		if !strings.Contains(view, "Build Progress: my-service") {
			t.Error("View should contain title with service name")
		}
	})

	t.Run("renders build strategy", func(t *testing.T) {
		model := NewBuildProgressModel("build-123", "api", "auto-go")
		view := model.View()

		if !strings.Contains(view, "Strategy:") {
			t.Error("View should contain 'Strategy:' label")
		}
		if !strings.Contains(view, "auto-go") {
			t.Error("View should contain the build strategy")
		}
	})

	t.Run("renders all phases", func(t *testing.T) {
		model := NewBuildProgressModel("build-123", "api", "auto-go")
		view := model.View()

		expectedPhases := []string{
			"Detection",
			"Generating Flake",
			"Calculating Hash",
			"Building",
			"Pushing to Cache",
		}

		for _, phase := range expectedPhases {
			if !strings.Contains(view, phase) {
				t.Errorf("View should contain phase: %s", phase)
			}
		}
	})

	t.Run("renders progress bar when percent > 0", func(t *testing.T) {
		model := NewBuildProgressModel("build-123", "api", "auto-go")
		model.SetProgress(&BuildProgress{
			Phase:   PhaseBuilding,
			Percent: 50,
			Message: "Building dependencies...",
		})
		view := model.View()

		if !strings.Contains(view, "50%") {
			t.Error("View should contain progress percentage")
		}
		if !strings.Contains(view, "Building dependencies...") {
			t.Error("View should contain progress message")
		}
	})

	t.Run("renders logs when showLogs is true", func(t *testing.T) {
		model := NewBuildProgressModel("build-123", "api", "auto-go")
		model.AddLog("Test log message")
		model.SetShowLogs(true)
		view := model.View()

		if !strings.Contains(view, "Logs") {
			t.Error("View should contain 'Logs' section when showing logs")
		}
		if !strings.Contains(view, "Test log message") {
			t.Error("View should contain log message when showing logs")
		}
	})

	t.Run("renders error when present", func(t *testing.T) {
		model := NewBuildProgressModel("build-123", "api", "auto-go")
		model.AdvanceToPhase(PhaseBuilding)
		model.MarkFailed("Build failed: missing dependency")
		view := model.View()

		if !strings.Contains(view, "Build Failed") {
			t.Error("View should contain 'Build Failed' when error present")
		}
		if !strings.Contains(view, "Build failed: missing dependency") {
			t.Error("View should contain error message")
		}
	})

	t.Run("renders help text", func(t *testing.T) {
		model := NewBuildProgressModel("build-123", "api", "auto-go")
		view := model.View()

		if !strings.Contains(view, "View Logs") {
			t.Error("View should contain 'View Logs' help text")
		}
		if !strings.Contains(view, "Cancel") {
			t.Error("View should contain 'Cancel' help text")
		}
	})

	t.Run("help text changes when logs are shown", func(t *testing.T) {
		model := NewBuildProgressModel("build-123", "api", "auto-go")
		model.SetShowLogs(true)
		view := model.View()

		if !strings.Contains(view, "Hide Logs") {
			t.Error("View should contain 'Hide Logs' when logs are shown")
		}
	})
}

// TestUpdatePhaseStatus tests the UpdatePhaseStatus method.
func TestUpdatePhaseStatus(t *testing.T) {
	model := NewBuildProgressModel("build-123", "api", "auto-go")

	model.UpdatePhaseStatus(PhaseBuilding, PhaseStatusRunning, "Compiling...", 0)

	var buildingPhase *BuildPhaseStatus
	for i := range model.phases {
		if model.phases[i].Phase == PhaseBuilding {
			buildingPhase = &model.phases[i]
			break
		}
	}

	if buildingPhase == nil {
		t.Fatal("Building phase not found")
	}
	if buildingPhase.Status != PhaseStatusRunning {
		t.Errorf("Status: expected running, got %s", buildingPhase.Status)
	}
	if buildingPhase.Message != "Compiling..." {
		t.Errorf("Message: expected 'Compiling...', got %s", buildingPhase.Message)
	}
}
