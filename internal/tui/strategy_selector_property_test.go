package tui

import (
	"testing"

	"github.com/narvanalabs/narvana-cli/internal/api"
	"pgregory.net/rapid"
)

// **Feature: tui-api-alignment, Property 1: Build Strategy Validation Consistency**
// **Validates: Requirements 1.2**
// For any string input, the build strategy validation function SHALL return true
// if and only if the input matches one of the valid build strategies
// (flake, auto-go, auto-rust, auto-node, auto-python, dockerfile, nixpacks, auto).
func TestBuildStrategyValidationConsistency(t *testing.T) {
	// Define the set of valid strategies
	validStrategies := map[string]bool{
		"flake":       true,
		"auto-go":     true,
		"auto-rust":   true,
		"auto-node":   true,
		"auto-python": true,
		"dockerfile":  true,
		"nixpacks":    true,
		"auto":        true,
	}

	rapid.Check(t, func(t *rapid.T) {
		// Generate a random string that could be a strategy
		input := rapid.StringMatching(`[a-z0-9-]{1,20}`).Draw(t, "input")

		// Check if it's valid according to our function
		isValid := ValidateBuildStrategy(input)

		// Check if it's in our known valid set
		_, shouldBeValid := validStrategies[input]

		// The validation result should match whether it's in the valid set
		if isValid != shouldBeValid {
			t.Fatalf("ValidateBuildStrategy(%q) = %v, but expected %v based on valid strategies set",
				input, isValid, shouldBeValid)
		}
	})
}

// TestValidStrategiesAreAccepted verifies that all valid strategies are accepted.
func TestValidStrategiesAreAccepted(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Pick a random valid strategy
		strategies := api.ValidBuildStrategies()
		idx := rapid.IntRange(0, len(strategies)-1).Draw(t, "strategyIndex")
		strategy := strategies[idx]

		// Validate it
		isValid := ValidateBuildStrategy(string(strategy))

		if !isValid {
			t.Fatalf("ValidateBuildStrategy(%q) should return true for valid strategy", strategy)
		}
	})
}

// TestInvalidStrategiesAreRejected verifies that invalid strategies are rejected.
func TestInvalidStrategiesAreRejected(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate strings that are definitely not valid strategies
		invalidType := rapid.IntRange(0, 4).Draw(t, "invalidType")

		var invalidStrategy string
		switch invalidType {
		case 0:
			// Random string with uppercase
			invalidStrategy = rapid.StringMatching(`[A-Z][a-z0-9-]{1,10}`).Draw(t, "uppercase")
		case 1:
			// String with spaces
			invalidStrategy = rapid.StringMatching(`[a-z]+ [a-z]+`).Draw(t, "withSpaces")
		case 2:
			// String with special characters
			invalidStrategy = rapid.StringMatching(`[a-z]+[!@#$%]+`).Draw(t, "specialChars")
		case 3:
			// Known invalid strategy names
			invalidNames := []string{"auto-java", "auto-ruby", "docker", "nix", "manual", "custom"}
			idx := rapid.IntRange(0, len(invalidNames)-1).Draw(t, "invalidNameIdx")
			invalidStrategy = invalidNames[idx]
		case 4:
			// Empty or very long strings
			if rapid.Bool().Draw(t, "isEmpty") {
				invalidStrategy = ""
			} else {
				invalidStrategy = rapid.StringMatching(`[a-z]{50,100}`).Draw(t, "tooLong")
			}
		}

		// Validate it
		isValid := ValidateBuildStrategy(invalidStrategy)

		if isValid {
			t.Fatalf("ValidateBuildStrategy(%q) should return false for invalid strategy", invalidStrategy)
		}
	})
}


// **Feature: tui-api-alignment, Property 2: Strategy-Specific Fields Display**
// **Validates: Requirements 2.1, 2.2, 2.3, 2.4**
// For any build strategy selection, the form SHALL display exactly the fields
// appropriate for that strategy (Go fields for auto-go, Node fields for auto-node, etc.).
func TestStrategySpecificFieldsDisplay(t *testing.T) {
	// Define expected fields for each strategy
	expectedFields := map[api.BuildStrategy][]string{
		api.BuildStrategyAutoGo: {"Go Version", "Entry Point", "CGO Enabled"},
		api.BuildStrategyAutoNode: {"Node Version", "Package Manager", "Build Command", "Start Command"},
		api.BuildStrategyAutoRust: {"Rust Edition", "Entry Point"},
		api.BuildStrategyAutoPython: {"Python Version", "Entry Point"},
		api.BuildStrategyDockerfile: {"Dockerfile Path", "Build Context"},
		api.BuildStrategyNixpacks: {"Build Command", "Start Command"},
		api.BuildStrategyFlake: {"Flake Output"},
		api.BuildStrategyAuto: {},
	}

	rapid.Check(t, func(t *rapid.T) {
		// Pick a random strategy
		strategies := api.ValidBuildStrategies()
		idx := rapid.IntRange(0, len(strategies)-1).Draw(t, "strategyIndex")
		strategy := strategies[idx]

		// Get the fields for this strategy
		fields := GetStrategyFields(strategy)

		// Get expected field labels
		expected, ok := expectedFields[strategy]
		if !ok {
			t.Fatalf("No expected fields defined for strategy %q", strategy)
		}

		// Check that we have the right number of fields
		if len(fields) != len(expected) {
			t.Fatalf("GetStrategyFields(%q) returned %d fields, expected %d",
				strategy, len(fields), len(expected))
		}

		// Check that all expected fields are present
		fieldLabels := make(map[string]bool)
		for _, f := range fields {
			fieldLabels[f.Label] = true
		}

		for _, expectedLabel := range expected {
			if !fieldLabels[expectedLabel] {
				t.Fatalf("GetStrategyFields(%q) missing expected field %q",
					strategy, expectedLabel)
			}
		}
	})
}

// TestGoStrategyHasGoSpecificFields verifies Go strategy has Go-specific fields.
func TestGoStrategyHasGoSpecificFields(t *testing.T) {
	fields := GetStrategyFields(api.BuildStrategyAutoGo)

	// Must have Go Version field
	hasGoVersion := false
	hasCGO := false
	for _, f := range fields {
		if f.Label == "Go Version" {
			hasGoVersion = true
		}
		if f.Label == "CGO Enabled" {
			hasCGO = true
		}
	}

	if !hasGoVersion {
		t.Fatal("auto-go strategy must have 'Go Version' field")
	}
	if !hasCGO {
		t.Fatal("auto-go strategy must have 'CGO Enabled' field")
	}
}

// TestNodeStrategyHasNodeSpecificFields verifies Node strategy has Node-specific fields.
func TestNodeStrategyHasNodeSpecificFields(t *testing.T) {
	fields := GetStrategyFields(api.BuildStrategyAutoNode)

	// Must have Node Version and Package Manager fields
	hasNodeVersion := false
	hasPackageManager := false
	for _, f := range fields {
		if f.Label == "Node Version" {
			hasNodeVersion = true
		}
		if f.Label == "Package Manager" {
			hasPackageManager = true
			// Package manager should have options
			if len(f.Options) == 0 {
				t.Fatal("Package Manager field should have options")
			}
		}
	}

	if !hasNodeVersion {
		t.Fatal("auto-node strategy must have 'Node Version' field")
	}
	if !hasPackageManager {
		t.Fatal("auto-node strategy must have 'Package Manager' field")
	}
}

// TestRustStrategyHasRustSpecificFields verifies Rust strategy has Rust-specific fields.
func TestRustStrategyHasRustSpecificFields(t *testing.T) {
	fields := GetStrategyFields(api.BuildStrategyAutoRust)

	// Must have Rust Edition field
	hasRustEdition := false
	for _, f := range fields {
		if f.Label == "Rust Edition" {
			hasRustEdition = true
			// Rust edition should have options
			if len(f.Options) == 0 {
				t.Fatal("Rust Edition field should have options")
			}
		}
	}

	if !hasRustEdition {
		t.Fatal("auto-rust strategy must have 'Rust Edition' field")
	}
}

// TestPythonStrategyHasPythonSpecificFields verifies Python strategy has Python-specific fields.
func TestPythonStrategyHasPythonSpecificFields(t *testing.T) {
	fields := GetStrategyFields(api.BuildStrategyAutoPython)

	// Must have Python Version field
	hasPythonVersion := false
	for _, f := range fields {
		if f.Label == "Python Version" {
			hasPythonVersion = true
		}
	}

	if !hasPythonVersion {
		t.Fatal("auto-python strategy must have 'Python Version' field")
	}
}


// **Feature: tui-api-alignment, Property 3: OCI Enforcement for Dockerfile/Nixpacks**
// **Validates: Requirements 2.8**
// For any service configuration with dockerfile or nixpacks strategy,
// the build type SHALL always be set to "oci" regardless of user input.
func TestOCIEnforcementForDockerfileNixpacks(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Pick either dockerfile or nixpacks strategy
		strategies := []api.BuildStrategy{api.BuildStrategyDockerfile, api.BuildStrategyNixpacks}
		idx := rapid.IntRange(0, len(strategies)-1).Draw(t, "strategyIndex")
		strategy := strategies[idx]

		// Generate a random build type that user might try to set
		buildTypes := []api.BuildType{api.BuildTypeOCI, api.BuildTypePureNix}
		btIdx := rapid.IntRange(0, len(buildTypes)-1).Draw(t, "buildTypeIndex")
		userBuildType := buildTypes[btIdx]

		// Enforce the build type
		enforcedType := EnforceBuildType(strategy, userBuildType)

		// The enforced type should always be OCI for dockerfile/nixpacks
		if enforcedType != api.BuildTypeOCI {
			t.Fatalf("EnforceBuildType(%q, %q) = %q, expected %q",
				strategy, userBuildType, enforcedType, api.BuildTypeOCI)
		}

		// RequiresOCIBuildType should return true
		if !RequiresOCIBuildType(strategy) {
			t.Fatalf("RequiresOCIBuildType(%q) should return true", strategy)
		}

		// IsBuildTypeEditable should return false
		if IsBuildTypeEditable(strategy) {
			t.Fatalf("IsBuildTypeEditable(%q) should return false", strategy)
		}
	})
}

// TestNonOCIStrategiesAllowBuildTypeChoice verifies that non-dockerfile/nixpacks strategies
// allow the user to choose the build type.
func TestNonOCIStrategiesAllowBuildTypeChoice(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Pick a strategy that is NOT dockerfile or nixpacks
		nonOCIStrategies := []api.BuildStrategy{
			api.BuildStrategyFlake,
			api.BuildStrategyAutoGo,
			api.BuildStrategyAutoRust,
			api.BuildStrategyAutoNode,
			api.BuildStrategyAutoPython,
			api.BuildStrategyAuto,
		}
		idx := rapid.IntRange(0, len(nonOCIStrategies)-1).Draw(t, "strategyIndex")
		strategy := nonOCIStrategies[idx]

		// Generate a random build type
		buildTypes := []api.BuildType{api.BuildTypeOCI, api.BuildTypePureNix}
		btIdx := rapid.IntRange(0, len(buildTypes)-1).Draw(t, "buildTypeIndex")
		userBuildType := buildTypes[btIdx]

		// Enforce the build type - should return the user's choice unchanged
		enforcedType := EnforceBuildType(strategy, userBuildType)

		if enforcedType != userBuildType {
			t.Fatalf("EnforceBuildType(%q, %q) = %q, expected user's choice %q",
				strategy, userBuildType, enforcedType, userBuildType)
		}

		// RequiresOCIBuildType should return false
		if RequiresOCIBuildType(strategy) {
			t.Fatalf("RequiresOCIBuildType(%q) should return false", strategy)
		}

		// IsBuildTypeEditable should return true
		if !IsBuildTypeEditable(strategy) {
			t.Fatalf("IsBuildTypeEditable(%q) should return true", strategy)
		}
	})
}

// TestGetDefaultBuildTypeForOCIStrategies verifies default build type for OCI-required strategies.
func TestGetDefaultBuildTypeForOCIStrategies(t *testing.T) {
	ociStrategies := []api.BuildStrategy{api.BuildStrategyDockerfile, api.BuildStrategyNixpacks}

	for _, strategy := range ociStrategies {
		defaultType := GetDefaultBuildType(strategy)
		if defaultType != api.BuildTypeOCI {
			t.Fatalf("GetDefaultBuildType(%q) = %q, expected %q",
				strategy, defaultType, api.BuildTypeOCI)
		}
	}
}

// TestGetDefaultBuildTypeForNonOCIStrategies verifies default build type for non-OCI strategies.
func TestGetDefaultBuildTypeForNonOCIStrategies(t *testing.T) {
	nonOCIStrategies := []api.BuildStrategy{
		api.BuildStrategyFlake,
		api.BuildStrategyAutoGo,
		api.BuildStrategyAutoRust,
		api.BuildStrategyAutoNode,
		api.BuildStrategyAutoPython,
		api.BuildStrategyAuto,
	}

	for _, strategy := range nonOCIStrategies {
		defaultType := GetDefaultBuildType(strategy)
		if defaultType != api.BuildTypePureNix {
			t.Fatalf("GetDefaultBuildType(%q) = %q, expected %q",
				strategy, defaultType, api.BuildTypePureNix)
		}
	}
}
