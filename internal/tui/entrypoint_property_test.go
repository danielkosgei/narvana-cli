package tui

import (
	"testing"

	"github.com/narvanalabs/narvana-cli/internal/api"
	"pgregory.net/rapid"
)

// **Feature: tui-api-alignment, Property 13: Single Entry Point Auto-Selection**
// **Validates: Requirements 10.5**
// For any detection result with exactly one entry point, that entry point
// SHALL be automatically selected without user prompt.
func TestSingleEntryPointAutoSelection(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a single entry point
		entryPoint := rapid.StringMatching(`\./cmd/[a-z]+`).Draw(t, "entryPoint")
		entryPoints := []string{entryPoint}

		// Test ShouldAutoSelect
		if !ShouldAutoSelect(entryPoints) {
			t.Fatalf("ShouldAutoSelect should return true for single entry point %q", entryPoint)
		}

		// Test AutoSelectEntryPoint
		selected := AutoSelectEntryPoint(entryPoints)
		if selected != entryPoint {
			t.Fatalf("AutoSelectEntryPoint returned %q, expected %q", selected, entryPoint)
		}

		// Test PopulateFormFromDetection with single entry point
		result := &api.DetectionResult{
			Strategy:             api.BuildStrategyAutoGo,
			Framework:            "Go",
			Version:              "1.21",
			RecommendedBuildType: api.BuildTypePureNix,
			EntryPoints:          entryPoints,
			Confidence:           0.95,
		}

		state := PopulateFormFromDetection(result)
		if state == nil {
			t.Fatal("PopulateFormFromDetection returned nil")
		}

		// Verify the entry point was auto-selected
		if state.SelectedEntryPoint != entryPoint {
			t.Fatalf("SelectedEntryPoint not auto-selected: got %q, expected %q",
				state.SelectedEntryPoint, entryPoint)
		}

		// Verify the entry point was set in BuildConfig
		if state.BuildConfig == nil {
			t.Fatal("BuildConfig is nil")
		}
		if state.BuildConfig.EntryPoint != entryPoint {
			t.Fatalf("BuildConfig.EntryPoint not set: got %q, expected %q",
				state.BuildConfig.EntryPoint, entryPoint)
		}
	})
}

// TestMultipleEntryPointsNoAutoSelect verifies that multiple entry points
// do not trigger auto-selection (user must choose).
func TestMultipleEntryPointsNoAutoSelect(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate 2-5 entry points
		numEntryPoints := rapid.IntRange(2, 5).Draw(t, "numEntryPoints")
		entryPoints := make([]string, numEntryPoints)
		for i := 0; i < numEntryPoints; i++ {
			entryPoints[i] = rapid.StringMatching(`\./cmd/[a-z]+`).Draw(t, "entryPoint")
		}

		// Test ShouldAutoSelect - should return false for multiple entry points
		if ShouldAutoSelect(entryPoints) {
			t.Fatalf("ShouldAutoSelect should return false for %d entry points", numEntryPoints)
		}

		// Test AutoSelectEntryPoint - should return empty string for multiple entry points
		selected := AutoSelectEntryPoint(entryPoints)
		if selected != "" {
			t.Fatalf("AutoSelectEntryPoint should return empty string for multiple entry points, got %q", selected)
		}
	})
}

// TestEmptyEntryPointsNoAutoSelect verifies that empty entry points
// do not trigger auto-selection.
func TestEmptyEntryPointsNoAutoSelect(t *testing.T) {
	// Test with nil
	if ShouldAutoSelect(nil) {
		t.Fatal("ShouldAutoSelect should return false for nil entry points")
	}
	if AutoSelectEntryPoint(nil) != "" {
		t.Fatal("AutoSelectEntryPoint should return empty string for nil entry points")
	}

	// Test with empty slice
	if ShouldAutoSelect([]string{}) {
		t.Fatal("ShouldAutoSelect should return false for empty entry points")
	}
	if AutoSelectEntryPoint([]string{}) != "" {
		t.Fatal("AutoSelectEntryPoint should return empty string for empty entry points")
	}
}


// **Feature: tui-api-alignment, Property 12: Entry Point Selection Population**
// **Validates: Requirements 10.4**
// For any entry point selection, the selected entry point SHALL be correctly
// populated in the BuildConfig.EntryPoint field.
func TestEntryPointSelectionPopulation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random entry point
		entryPoint := rapid.StringMatching(`\./cmd/[a-z]+`).Draw(t, "entryPoint")

		// Create a form state
		state := &AddServiceFormState{
			Name:    "test-service",
			GitRepo: "github.com/test/repo",
		}

		// Populate the entry point
		PopulateEntryPointInBuildConfig(state, entryPoint)

		// Verify SelectedEntryPoint is set
		if state.SelectedEntryPoint != entryPoint {
			t.Fatalf("SelectedEntryPoint not set: got %q, expected %q",
				state.SelectedEntryPoint, entryPoint)
		}

		// Verify BuildConfig is initialized
		if state.BuildConfig == nil {
			t.Fatal("BuildConfig not initialized")
		}

		// Verify BuildConfig.EntryPoint is set
		if state.BuildConfig.EntryPoint != entryPoint {
			t.Fatalf("BuildConfig.EntryPoint not set: got %q, expected %q",
				state.BuildConfig.EntryPoint, entryPoint)
		}
	})
}

// TestEntryPointPopulationWithExistingBuildConfig verifies that entry point
// population works when BuildConfig already exists.
func TestEntryPointPopulationWithExistingBuildConfig(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random entry point
		entryPoint := rapid.StringMatching(`\./cmd/[a-z]+`).Draw(t, "entryPoint")

		// Create a form state with existing BuildConfig
		state := &AddServiceFormState{
			Name:    "test-service",
			GitRepo: "github.com/test/repo",
			BuildConfig: &api.BuildConfig{
				GoVersion:  "1.21",
				CGOEnabled: true,
			},
		}

		// Populate the entry point
		PopulateEntryPointInBuildConfig(state, entryPoint)

		// Verify existing BuildConfig values are preserved
		if state.BuildConfig.GoVersion != "1.21" {
			t.Fatalf("GoVersion was modified: got %q, expected %q",
				state.BuildConfig.GoVersion, "1.21")
		}
		if !state.BuildConfig.CGOEnabled {
			t.Fatal("CGOEnabled was modified")
		}

		// Verify entry point is set
		if state.BuildConfig.EntryPoint != entryPoint {
			t.Fatalf("BuildConfig.EntryPoint not set: got %q, expected %q",
				state.BuildConfig.EntryPoint, entryPoint)
		}
	})
}

// TestEntryPointPopulationWithNilState verifies that PopulateEntryPointInBuildConfig
// handles nil state gracefully.
func TestEntryPointPopulationWithNilState(t *testing.T) {
	// Should not panic
	PopulateEntryPointInBuildConfig(nil, "./cmd/api")
}

// TestEntryPointSelectorModel verifies the EntryPointSelectorModel behavior.
func TestEntryPointSelectorModel(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate 1-5 entry points
		numEntryPoints := rapid.IntRange(1, 5).Draw(t, "numEntryPoints")
		entryPoints := make([]string, numEntryPoints)
		for i := 0; i < numEntryPoints; i++ {
			entryPoints[i] = rapid.StringMatching(`\./cmd/[a-z]+`).Draw(t, "entryPoint")
		}

		// Create selector
		selector := NewEntryPointSelectorModel(entryPoints)

		// Verify initial state
		if selector.GetSelectedIndex() != 0 {
			t.Fatalf("Initial selected index should be 0, got %d", selector.GetSelectedIndex())
		}

		if selector.Selected() != entryPoints[0] {
			t.Fatalf("Initial selected entry point should be %q, got %q",
				entryPoints[0], selector.Selected())
		}

		if !selector.IsFocused() {
			t.Fatal("Selector should be focused by default")
		}

		if selector.IsConfirmed() {
			t.Fatal("Selector should not be confirmed initially")
		}

		if selector.IsCancelled() {
			t.Fatal("Selector should not be cancelled initially")
		}

		// Verify entry points are stored
		storedEntryPoints := selector.GetEntryPoints()
		if len(storedEntryPoints) != len(entryPoints) {
			t.Fatalf("Wrong number of entry points: got %d, expected %d",
				len(storedEntryPoints), len(entryPoints))
		}

		// Verify HasMultipleEntryPoints
		expectedMultiple := numEntryPoints > 1
		if selector.HasMultipleEntryPoints() != expectedMultiple {
			t.Fatalf("HasMultipleEntryPoints returned %v, expected %v",
				selector.HasMultipleEntryPoints(), expectedMultiple)
		}
	})
}

// TestEntryPointSelectorSetSelected verifies SetSelected method.
func TestEntryPointSelectorSetSelected(t *testing.T) {
	entryPoints := []string{"./cmd/api", "./cmd/worker", "./cmd/scheduler"}
	selector := NewEntryPointSelectorModel(entryPoints)

	// Set to second entry point
	selector.SetSelected("./cmd/worker")
	if selector.Selected() != "./cmd/worker" {
		t.Fatalf("SetSelected failed: got %q, expected %q",
			selector.Selected(), "./cmd/worker")
	}
	if selector.GetSelectedIndex() != 1 {
		t.Fatalf("SetSelected index wrong: got %d, expected %d",
			selector.GetSelectedIndex(), 1)
	}

	// Set to non-existent entry point (should not change)
	selector.SetSelected("./cmd/nonexistent")
	if selector.Selected() != "./cmd/worker" {
		t.Fatalf("SetSelected should not change for non-existent entry point: got %q",
			selector.Selected())
	}
}

// TestExtractEntryPointName verifies the extractEntryPointName helper function.
func TestExtractEntryPointName(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{"./cmd/api", "api"},
		{"./cmd/worker", "worker"},
		{"cmd/api", "api"},
		{"main.go", "main"},
		{"src/main.py", "main"},
		{"./src/app.rs", "app"},
		{"./index.js", "index"},
		{"./server.ts", "server"},
		{"api", "api"},
		{"", ""},
	}

	for _, tc := range testCases {
		result := extractEntryPointName(tc.input)
		if result != tc.expected {
			t.Errorf("extractEntryPointName(%q) = %q, expected %q",
				tc.input, result, tc.expected)
		}
	}
}

// TestEmptyEntryPointSelector verifies behavior with empty entry points.
func TestEmptyEntryPointSelector(t *testing.T) {
	selector := NewEntryPointSelectorModel([]string{})

	if selector.Selected() != "" {
		t.Fatalf("Selected should return empty string for empty entry points, got %q",
			selector.Selected())
	}

	if selector.HasMultipleEntryPoints() {
		t.Fatal("HasMultipleEntryPoints should return false for empty entry points")
	}
}
