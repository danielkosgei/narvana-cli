package tui

import (
	"testing"

	"github.com/narvanalabs/narvana-cli/internal/api"
	"pgregory.net/rapid"
)

// **Feature: tui-api-alignment, Property 4: Detection Result Population**
// **Validates: Requirements 3.5**
// For any valid detection result, accepting the result SHALL populate all
// corresponding form fields with the detected values.
func TestDetectionResultPopulation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random detection result
		result := generateDetectionResult(t)

		// Populate form from detection
		state := PopulateFormFromDetection(result)

		// Verify the form state is not nil
		if state == nil {
			t.Fatal("PopulateFormFromDetection returned nil for valid result")
		}

		// Verify strategy is populated
		if state.BuildStrategy != result.Strategy {
			t.Fatalf("BuildStrategy not populated: got %q, expected %q",
				state.BuildStrategy, result.Strategy)
		}

		// Verify build type is populated
		if state.BuildType != result.RecommendedBuildType {
			t.Fatalf("BuildType not populated: got %q, expected %q",
				state.BuildType, result.RecommendedBuildType)
		}

		// Verify detection result is stored
		if state.DetectionResult != result {
			t.Fatal("DetectionResult not stored in form state")
		}

		// Verify build config is initialized
		if state.BuildConfig == nil {
			t.Fatal("BuildConfig not initialized")
		}

		// Verify suggested config values are populated
		verifySuggestedConfigPopulation(t, result, state)

		// Verify entry point handling
		verifyEntryPointPopulation(t, result, state)
	})
}

// generateDetectionResult generates a random valid detection result.
func generateDetectionResult(t *rapid.T) *api.DetectionResult {
	strategies := api.ValidBuildStrategies()
	strategyIdx := rapid.IntRange(0, len(strategies)-1).Draw(t, "strategyIndex")
	strategy := strategies[strategyIdx]

	buildTypes := []api.BuildType{api.BuildTypeOCI, api.BuildTypePureNix}
	buildTypeIdx := rapid.IntRange(0, len(buildTypes)-1).Draw(t, "buildTypeIndex")
	buildType := buildTypes[buildTypeIdx]

	// Generate suggested config based on strategy
	suggestedConfig := generateSuggestedConfig(t, strategy)

	// Generate entry points
	numEntryPoints := rapid.IntRange(0, 3).Draw(t, "numEntryPoints")
	entryPoints := make([]string, numEntryPoints)
	for i := 0; i < numEntryPoints; i++ {
		entryPoints[i] = rapid.StringMatching(`\./cmd/[a-z]+`).Draw(t, "entryPoint")
	}

	// Generate warnings
	numWarnings := rapid.IntRange(0, 2).Draw(t, "numWarnings")
	warnings := make([]string, numWarnings)
	for i := 0; i < numWarnings; i++ {
		warnings[i] = rapid.StringMatching(`[A-Za-z ]+`).Draw(t, "warning")
	}

	return &api.DetectionResult{
		Strategy:             strategy,
		Framework:            rapid.StringMatching(`[A-Za-z]+`).Draw(t, "framework"),
		Version:              rapid.StringMatching(`[0-9]+\.[0-9]+`).Draw(t, "version"),
		SuggestedConfig:      suggestedConfig,
		RecommendedBuildType: buildType,
		EntryPoints:          entryPoints,
		Confidence:           rapid.Float64Range(0.0, 1.0).Draw(t, "confidence"),
		Warnings:             warnings,
	}
}

// generateSuggestedConfig generates strategy-specific suggested config.
func generateSuggestedConfig(t *rapid.T, strategy api.BuildStrategy) map[string]interface{} {
	config := make(map[string]interface{})

	switch strategy {
	case api.BuildStrategyAutoGo:
		config["go_version"] = rapid.StringMatching(`1\.(19|20|21|22)`).Draw(t, "goVersion")
		config["cgo_enabled"] = rapid.Bool().Draw(t, "cgoEnabled")
	case api.BuildStrategyAutoNode:
		config["node_version"] = rapid.StringMatching(`(18|20|22)`).Draw(t, "nodeVersion")
		config["package_manager"] = rapid.SampledFrom([]string{"npm", "yarn", "pnpm"}).Draw(t, "packageManager")
	case api.BuildStrategyAutoRust:
		config["rust_edition"] = rapid.SampledFrom([]string{"2018", "2021"}).Draw(t, "rustEdition")
	case api.BuildStrategyAutoPython:
		config["python_version"] = rapid.StringMatching(`3\.(9|10|11|12)`).Draw(t, "pythonVersion")
	}

	// Common options (randomly include)
	if rapid.Bool().Draw(t, "hasBuildCommand") {
		config["build_command"] = rapid.StringMatching(`[a-z]+ [a-z]+`).Draw(t, "buildCommand")
	}
	if rapid.Bool().Draw(t, "hasStartCommand") {
		config["start_command"] = rapid.StringMatching(`[a-z]+ [a-z]+`).Draw(t, "startCommand")
	}
	if rapid.Bool().Draw(t, "hasEntryPoint") {
		config["entry_point"] = rapid.StringMatching(`\./[a-z]+`).Draw(t, "entryPoint")
	}

	return config
}


// verifySuggestedConfigPopulation verifies that suggested config values are populated.
func verifySuggestedConfigPopulation(t *rapid.T, result *api.DetectionResult, state *AddServiceFormState) {
	if result.SuggestedConfig == nil {
		return
	}

	// Go-specific
	if v, ok := result.SuggestedConfig["go_version"].(string); ok {
		if state.BuildConfig.GoVersion != v {
			t.Fatalf("GoVersion not populated: got %q, expected %q",
				state.BuildConfig.GoVersion, v)
		}
	}
	if v, ok := result.SuggestedConfig["cgo_enabled"].(bool); ok {
		if state.BuildConfig.CGOEnabled != v {
			t.Fatalf("CGOEnabled not populated: got %v, expected %v",
				state.BuildConfig.CGOEnabled, v)
		}
	}

	// Node-specific
	if v, ok := result.SuggestedConfig["node_version"].(string); ok {
		if state.BuildConfig.NodeVersion != v {
			t.Fatalf("NodeVersion not populated: got %q, expected %q",
				state.BuildConfig.NodeVersion, v)
		}
	}
	if v, ok := result.SuggestedConfig["package_manager"].(string); ok {
		if state.BuildConfig.PackageManager != v {
			t.Fatalf("PackageManager not populated: got %q, expected %q",
				state.BuildConfig.PackageManager, v)
		}
	}

	// Rust-specific
	if v, ok := result.SuggestedConfig["rust_edition"].(string); ok {
		if state.BuildConfig.RustEdition != v {
			t.Fatalf("RustEdition not populated: got %q, expected %q",
				state.BuildConfig.RustEdition, v)
		}
	}

	// Python-specific
	if v, ok := result.SuggestedConfig["python_version"].(string); ok {
		if state.BuildConfig.PythonVersion != v {
			t.Fatalf("PythonVersion not populated: got %q, expected %q",
				state.BuildConfig.PythonVersion, v)
		}
	}

	// Common options
	if v, ok := result.SuggestedConfig["build_command"].(string); ok {
		if state.BuildConfig.BuildCommand != v {
			t.Fatalf("BuildCommand not populated: got %q, expected %q",
				state.BuildConfig.BuildCommand, v)
		}
	}
	if v, ok := result.SuggestedConfig["start_command"].(string); ok {
		if state.BuildConfig.StartCommand != v {
			t.Fatalf("StartCommand not populated: got %q, expected %q",
				state.BuildConfig.StartCommand, v)
		}
	}
}

// verifyEntryPointPopulation verifies entry point handling.
func verifyEntryPointPopulation(t *rapid.T, result *api.DetectionResult, state *AddServiceFormState) {
	if len(result.EntryPoints) == 0 {
		// No entry points - nothing to verify
		return
	}

	if len(result.EntryPoints) == 1 {
		// Single entry point should be auto-selected
		if state.SelectedEntryPoint != result.EntryPoints[0] {
			t.Fatalf("Single entry point not auto-selected: got %q, expected %q",
				state.SelectedEntryPoint, result.EntryPoints[0])
		}
		if state.BuildConfig.EntryPoint != result.EntryPoints[0] {
			t.Fatalf("Single entry point not set in BuildConfig: got %q, expected %q",
				state.BuildConfig.EntryPoint, result.EntryPoints[0])
		}
	} else {
		// Multiple entry points - first should be default selected
		if state.SelectedEntryPoint != result.EntryPoints[0] {
			t.Fatalf("First entry point not default selected: got %q, expected %q",
				state.SelectedEntryPoint, result.EntryPoints[0])
		}
	}
}

// TestNilDetectionResultReturnsNil verifies that nil input returns nil.
func TestNilDetectionResultReturnsNil(t *testing.T) {
	state := PopulateFormFromDetection(nil)
	if state != nil {
		t.Fatal("PopulateFormFromDetection(nil) should return nil")
	}
}

// TestApplyDetectionToFormState verifies ApplyDetectionToFormState function.
func TestApplyDetectionToFormState(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random detection result
		result := generateDetectionResult(t)

		// Create an existing form state with some values
		existingState := &AddServiceFormState{
			Name:    rapid.StringMatching(`[a-z]+`).Draw(t, "name"),
			GitRepo: rapid.StringMatching(`github\.com/[a-z]+/[a-z]+`).Draw(t, "gitRepo"),
		}

		// Apply detection to existing state
		ApplyDetectionToFormState(existingState, result)

		// Verify strategy is updated
		if existingState.BuildStrategy != result.Strategy {
			t.Fatalf("BuildStrategy not updated: got %q, expected %q",
				existingState.BuildStrategy, result.Strategy)
		}

		// Verify build type is updated
		if existingState.BuildType != result.RecommendedBuildType {
			t.Fatalf("BuildType not updated: got %q, expected %q",
				existingState.BuildType, result.RecommendedBuildType)
		}

		// Verify detection result is stored
		if existingState.DetectionResult != result {
			t.Fatal("DetectionResult not stored")
		}

		// Verify build config is initialized
		if existingState.BuildConfig == nil {
			t.Fatal("BuildConfig not initialized")
		}

		// Verify original values are preserved
		if existingState.Name == "" {
			t.Fatal("Original Name was cleared")
		}
		if existingState.GitRepo == "" {
			t.Fatal("Original GitRepo was cleared")
		}
	})
}

// TestApplyDetectionToNilState verifies ApplyDetectionToFormState handles nil state.
func TestApplyDetectionToNilState(t *testing.T) {
	result := &api.DetectionResult{
		Strategy:             api.BuildStrategyAutoGo,
		RecommendedBuildType: api.BuildTypePureNix,
	}

	// Should not panic
	ApplyDetectionToFormState(nil, result)
}

// TestApplyDetectionWithNilResult verifies ApplyDetectionToFormState handles nil result.
func TestApplyDetectionWithNilResult(t *testing.T) {
	state := &AddServiceFormState{
		Name: "test",
	}

	// Should not panic and should not modify state
	ApplyDetectionToFormState(state, nil)

	if state.Name != "test" {
		t.Fatal("State was modified when result was nil")
	}
}

// TestHasMultipleEntryPoints verifies HasMultipleEntryPoints method.
func TestHasMultipleEntryPoints(t *testing.T) {
	// No detection result
	state := &AddServiceFormState{}
	if state.HasMultipleEntryPoints() {
		t.Fatal("HasMultipleEntryPoints should return false when DetectionResult is nil")
	}

	// Single entry point
	state.DetectionResult = &api.DetectionResult{
		EntryPoints: []string{"./cmd/api"},
	}
	if state.HasMultipleEntryPoints() {
		t.Fatal("HasMultipleEntryPoints should return false for single entry point")
	}

	// Multiple entry points
	state.DetectionResult = &api.DetectionResult{
		EntryPoints: []string{"./cmd/api", "./cmd/worker"},
	}
	if !state.HasMultipleEntryPoints() {
		t.Fatal("HasMultipleEntryPoints should return true for multiple entry points")
	}
}

// TestGetEntryPoints verifies GetEntryPoints method.
func TestGetEntryPoints(t *testing.T) {
	// No detection result
	state := &AddServiceFormState{}
	if state.GetEntryPoints() != nil {
		t.Fatal("GetEntryPoints should return nil when DetectionResult is nil")
	}

	// With entry points
	entryPoints := []string{"./cmd/api", "./cmd/worker"}
	state.DetectionResult = &api.DetectionResult{
		EntryPoints: entryPoints,
	}
	result := state.GetEntryPoints()
	if len(result) != len(entryPoints) {
		t.Fatalf("GetEntryPoints returned wrong number of entry points: got %d, expected %d",
			len(result), len(entryPoints))
	}
}

// TestGetWarnings verifies GetWarnings method.
func TestGetWarnings(t *testing.T) {
	// No detection result
	state := &AddServiceFormState{}
	if state.GetWarnings() != nil {
		t.Fatal("GetWarnings should return nil when DetectionResult is nil")
	}

	// With warnings
	warnings := []string{"CGO detected", "Consider enabling CGO"}
	state.DetectionResult = &api.DetectionResult{
		Warnings: warnings,
	}
	result := state.GetWarnings()
	if len(result) != len(warnings) {
		t.Fatalf("GetWarnings returned wrong number of warnings: got %d, expected %d",
			len(result), len(warnings))
	}
}
