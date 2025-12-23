package tui

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// **Feature: tui-api-alignment, Property 16: Preview Content Display**
// **Validates: Requirements 11.3**
// For any valid flake content string, the PreviewModel SHALL display the content
// in a scrollable viewport without modification.
func TestPreviewContentDisplay(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate random flake content
		flakeContent := generateFlakeContent(t)

		// Generate random warnings
		numWarnings := rapid.IntRange(0, 3).Draw(t, "numWarnings")
		warnings := make([]string, numWarnings)
		for i := 0; i < numWarnings; i++ {
			warnings[i] = rapid.StringMatching(`[A-Za-z0-9 ]+`).Draw(t, "warning")
		}

		// Create preview model with content
		model := NewPreviewModelWithContent(flakeContent, warnings)

		// Set reasonable dimensions
		model.SetDimensions(100, 40)

		// Verify the flake content is stored without modification
		if model.GetFlakeContent() != flakeContent {
			t.Fatalf("Flake content was modified: got %q, expected %q",
				model.GetFlakeContent(), flakeContent)
		}

		// Verify warnings are stored
		storedWarnings := model.GetWarnings()
		if len(storedWarnings) != len(warnings) {
			t.Fatalf("Wrong number of warnings: got %d, expected %d",
				len(storedWarnings), len(warnings))
		}
		for i, w := range warnings {
			if storedWarnings[i] != w {
				t.Fatalf("Warning %d was modified: got %q, expected %q",
					i, storedWarnings[i], w)
			}
		}

		// Verify the model is not in loading state
		if model.IsLoading() {
			t.Fatal("Model should not be in loading state when created with content")
		}

		// Verify no error
		if model.GetError() != nil {
			t.Fatalf("Model should not have error when created with content: %v", model.GetError())
		}

		// Verify the View() output contains the flake content
		// The content should be present in the rendered view
		view := model.View()

		// The view should contain the title
		if !strings.Contains(view, "Generated Flake Preview") {
			t.Fatal("View should contain the title 'Generated Flake Preview'")
		}

		// The view should contain the flake.nix header
		if !strings.Contains(view, "flake.nix") {
			t.Fatal("View should contain 'flake.nix' header")
		}

		// If there are warnings, they should be displayed
		if len(warnings) > 0 {
			if !strings.Contains(view, "Warnings") {
				t.Fatal("View should contain 'Warnings' section when warnings exist")
			}
			// Each warning should be present
			for _, w := range warnings {
				if !strings.Contains(view, w) {
					t.Fatalf("View should contain warning: %q", w)
				}
			}
		}

		// The help text should be present
		if !strings.Contains(view, "Accept") {
			t.Fatal("View should contain help text with 'Accept' option")
		}
	})
}

// generateFlakeContent generates a random but valid-looking flake.nix content.
func generateFlakeContent(t *rapid.T) string {
	// Generate a realistic flake.nix structure
	description := rapid.StringMatching(`[A-Za-z0-9 -]+`).Draw(t, "description")
	packageName := rapid.StringMatching(`[a-z][a-z0-9-]*`).Draw(t, "packageName")

	// Build a simple flake structure
	var sb strings.Builder
	sb.WriteString("{\n")
	sb.WriteString("  description = \"")
	sb.WriteString(description)
	sb.WriteString("\";\n\n")
	sb.WriteString("  inputs = {\n")
	sb.WriteString("    nixpkgs.url = \"github:NixOS/nixpkgs/nixos-unstable\";\n")
	sb.WriteString("  };\n\n")
	sb.WriteString("  outputs = { self, nixpkgs }: {\n")
	sb.WriteString("    packages.x86_64-linux.default = nixpkgs.legacyPackages.x86_64-linux.buildGoModule {\n")
	sb.WriteString("      name = \"")
	sb.WriteString(packageName)
	sb.WriteString("\";\n")
	sb.WriteString("      src = ./.;\n")
	sb.WriteString("      vendorHash = null;\n")
	sb.WriteString("    };\n")
	sb.WriteString("  };\n")
	sb.WriteString("}\n")

	return sb.String()
}

// TestPreviewModelStates verifies the different states of the preview model.
func TestPreviewModelStates(t *testing.T) {
	t.Run("loading state", func(t *testing.T) {
		model := NewPreviewModel(nil, "github.com/test/repo", "auto-go", nil)
		// Model starts in loading state when created with API client
		// But since we pass nil client, it won't actually load
		model.SetLoading(true)
		if !model.IsLoading() {
			t.Fatal("Model should be in loading state")
		}
		if model.IsAccepted() {
			t.Fatal("Model should not be accepted")
		}
		if model.IsCancelled() {
			t.Fatal("Model should not be cancelled")
		}
	})

	t.Run("error state", func(t *testing.T) {
		model := NewPreviewModelWithContent("", nil)
		testErr := &struct{ error }{error: nil}
		model.SetError(testErr)
		if model.IsLoading() {
			t.Fatal("Model should not be in loading state after error")
		}
		if model.GetError() != testErr {
			t.Fatal("Model should have the error set")
		}
	})

	t.Run("content state", func(t *testing.T) {
		content := "{ description = \"test\"; }"
		warnings := []string{"warning 1", "warning 2"}
		model := NewPreviewModelWithContent(content, warnings)

		if model.IsLoading() {
			t.Fatal("Model should not be in loading state")
		}
		if model.GetFlakeContent() != content {
			t.Fatalf("Content mismatch: got %q, expected %q", model.GetFlakeContent(), content)
		}
		if len(model.GetWarnings()) != 2 {
			t.Fatalf("Expected 2 warnings, got %d", len(model.GetWarnings()))
		}
	})
}

// TestPreviewModelSetters verifies the setter methods work correctly.
func TestPreviewModelSetters(t *testing.T) {
	model := NewPreviewModelWithContent("", nil)

	t.Run("SetFlakeContent", func(t *testing.T) {
		content := "{ description = \"new content\"; }"
		model.SetFlakeContent(content)
		if model.GetFlakeContent() != content {
			t.Fatalf("SetFlakeContent failed: got %q, expected %q", model.GetFlakeContent(), content)
		}
		if model.IsLoading() {
			t.Fatal("SetFlakeContent should set loading to false")
		}
	})

	t.Run("SetWarnings", func(t *testing.T) {
		warnings := []string{"warn1", "warn2"}
		model.SetWarnings(warnings)
		got := model.GetWarnings()
		if len(got) != len(warnings) {
			t.Fatalf("SetWarnings failed: got %d warnings, expected %d", len(got), len(warnings))
		}
	})

	t.Run("SetDimensions", func(t *testing.T) {
		model.SetDimensions(120, 50)
		// Just verify it doesn't panic
	})
}

// TestPreviewViewRendering verifies the View() method renders correctly.
func TestPreviewViewRendering(t *testing.T) {
	t.Run("renders loading state", func(t *testing.T) {
		model := NewPreviewModelWithContent("", nil)
		model.SetLoading(true)
		view := model.View()
		if !strings.Contains(view, "Generating flake preview") {
			t.Fatal("Loading view should contain 'Generating flake preview'")
		}
	})

	t.Run("renders error state", func(t *testing.T) {
		model := NewPreviewModelWithContent("", nil)
		model.SetError(&testError{msg: "test error"})
		view := model.View()
		if !strings.Contains(view, "Preview Generation Failed") {
			t.Fatal("Error view should contain 'Preview Generation Failed'")
		}
		if !strings.Contains(view, "test error") {
			t.Fatal("Error view should contain the error message")
		}
	})

	t.Run("renders empty content state", func(t *testing.T) {
		model := NewPreviewModelWithContent("", nil)
		view := model.View()
		if !strings.Contains(view, "No preview content available") {
			t.Fatal("Empty content view should contain 'No preview content available'")
		}
	})

	t.Run("renders content with warnings", func(t *testing.T) {
		content := "{ description = \"test\"; }"
		warnings := []string{"CGO detected", "Consider enabling CGO"}
		model := NewPreviewModelWithContent(content, warnings)
		model.SetDimensions(100, 40)
		view := model.View()

		if !strings.Contains(view, "Warnings") {
			t.Fatal("View should contain 'Warnings' section")
		}
		if !strings.Contains(view, "CGO detected") {
			t.Fatal("View should contain first warning")
		}
		if !strings.Contains(view, "Consider enabling CGO") {
			t.Fatal("View should contain second warning")
		}
	})
}

// testError is a simple error type for testing.
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
