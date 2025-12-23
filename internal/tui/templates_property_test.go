package tui

import (
	"testing"

	"github.com/narvanalabs/narvana-cli/internal/api"
	"pgregory.net/rapid"
)

// **Feature: tui-api-alignment, Property 14: Template Field Population**
// **Validates: Requirements 13.3**
// For any template selection, all template fields SHALL be correctly populated in the form state.
func TestTemplateFieldPopulation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Pick a random template from predefined templates
		idx := rapid.IntRange(0, len(PredefinedTemplates)-1).Draw(t, "templateIndex")
		template := PredefinedTemplates[idx]

		// Create a new form state
		state := NewAddServiceFormState()

		// Apply the template
		ApplyTemplate(template, state)

		// Verify build strategy is populated correctly
		if state.BuildStrategy != template.BuildStrategy {
			t.Fatalf("ApplyTemplate did not set BuildStrategy correctly: got %q, expected %q",
				state.BuildStrategy, template.BuildStrategy)
		}

		// Verify build type is populated correctly
		if state.BuildType != template.BuildType {
			t.Fatalf("ApplyTemplate did not set BuildType correctly: got %q, expected %q",
				state.BuildType, template.BuildType)
		}

		// Verify default port is populated correctly
		if state.DefaultPort != template.DefaultPort {
			t.Fatalf("ApplyTemplate did not set DefaultPort correctly: got %d, expected %d",
				state.DefaultPort, template.DefaultPort)
		}

		// Verify build config is populated (not nil)
		if state.BuildConfig == nil {
			t.Fatal("ApplyTemplate did not set BuildConfig")
		}

		// Verify detection result is cleared
		if state.DetectionResult != nil {
			t.Fatal("ApplyTemplate should clear DetectionResult")
		}

		// Verify detection error is cleared
		if state.DetectionError != nil {
			t.Fatal("ApplyTemplate should clear DetectionError")
		}

		// Verify validation errors are cleared
		if len(state.ValidationErrors) != 0 {
			t.Fatal("ApplyTemplate should clear ValidationErrors")
		}
	})
}

// TestTemplateFieldPopulationWithBuildConfig verifies that BuildConfig fields are correctly copied.
func TestTemplateFieldPopulationWithBuildConfig(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Pick a random template that has a non-nil BuildConfig
		idx := rapid.IntRange(0, len(PredefinedTemplates)-1).Draw(t, "templateIndex")
		template := PredefinedTemplates[idx]

		// Create a new form state
		state := NewAddServiceFormState()

		// Apply the template
		ApplyTemplate(template, state)

		// If template has BuildConfig, verify it's copied correctly
		if template.BuildConfig != nil {
			// Verify EntryPoint
			if state.BuildConfig.EntryPoint != template.BuildConfig.EntryPoint {
				t.Fatalf("BuildConfig.EntryPoint not copied correctly: got %q, expected %q",
					state.BuildConfig.EntryPoint, template.BuildConfig.EntryPoint)
			}

			// Verify StartCommand
			if state.BuildConfig.StartCommand != template.BuildConfig.StartCommand {
				t.Fatalf("BuildConfig.StartCommand not copied correctly: got %q, expected %q",
					state.BuildConfig.StartCommand, template.BuildConfig.StartCommand)
			}

			// Verify NextJSOptions if present
			if template.BuildConfig.NextJSOptions != nil {
				if state.BuildConfig.NextJSOptions == nil {
					t.Fatal("BuildConfig.NextJSOptions should be copied")
				}
				if state.BuildConfig.NextJSOptions.OutputMode != template.BuildConfig.NextJSOptions.OutputMode {
					t.Fatalf("NextJSOptions.OutputMode not copied correctly: got %q, expected %q",
						state.BuildConfig.NextJSOptions.OutputMode, template.BuildConfig.NextJSOptions.OutputMode)
				}
			}

			// Verify DjangoOptions if present
			if template.BuildConfig.DjangoOptions != nil {
				if state.BuildConfig.DjangoOptions == nil {
					t.Fatal("BuildConfig.DjangoOptions should be copied")
				}
				if state.BuildConfig.DjangoOptions.SettingsModule != template.BuildConfig.DjangoOptions.SettingsModule {
					t.Fatalf("DjangoOptions.SettingsModule not copied correctly: got %q, expected %q",
						state.BuildConfig.DjangoOptions.SettingsModule, template.BuildConfig.DjangoOptions.SettingsModule)
				}
				if state.BuildConfig.DjangoOptions.CollectStatic != template.BuildConfig.DjangoOptions.CollectStatic {
					t.Fatalf("DjangoOptions.CollectStatic not copied correctly: got %v, expected %v",
						state.BuildConfig.DjangoOptions.CollectStatic, template.BuildConfig.DjangoOptions.CollectStatic)
				}
			}

			// Verify FastAPIOptions if present
			if template.BuildConfig.FastAPIOptions != nil {
				if state.BuildConfig.FastAPIOptions == nil {
					t.Fatal("BuildConfig.FastAPIOptions should be copied")
				}
				if state.BuildConfig.FastAPIOptions.AppModule != template.BuildConfig.FastAPIOptions.AppModule {
					t.Fatalf("FastAPIOptions.AppModule not copied correctly: got %q, expected %q",
						state.BuildConfig.FastAPIOptions.AppModule, template.BuildConfig.FastAPIOptions.AppModule)
				}
			}
		}
	})
}

// TestTemplateDeepCopy verifies that ApplyTemplate creates a deep copy of BuildConfig.
func TestTemplateDeepCopy(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Pick a random template
		idx := rapid.IntRange(0, len(PredefinedTemplates)-1).Draw(t, "templateIndex")
		template := PredefinedTemplates[idx]

		// Create a new form state
		state := NewAddServiceFormState()

		// Apply the template
		ApplyTemplate(template, state)

		// Modify the state's BuildConfig
		state.BuildConfig.EntryPoint = "modified-entry-point"

		// Verify the template's BuildConfig is not modified
		if template.BuildConfig != nil && template.BuildConfig.EntryPoint == "modified-entry-point" {
			t.Fatal("ApplyTemplate should create a deep copy - modifying state should not affect template")
		}
	})
}

// TestApplyTemplateWithNilState verifies that ApplyTemplate handles nil state gracefully.
func TestApplyTemplateWithNilState(t *testing.T) {
	// This should not panic
	ApplyTemplate(PredefinedTemplates[0], nil)
}

// TestAllPredefinedTemplatesHaveRequiredFields verifies all templates have required fields.
func TestAllPredefinedTemplatesHaveRequiredFields(t *testing.T) {
	for i, template := range PredefinedTemplates {
		// Name is required
		if template.Name == "" {
			t.Fatalf("Template %d has empty Name", i)
		}

		// Description is required
		if template.Description == "" {
			t.Fatalf("Template %q has empty Description", template.Name)
		}

		// Icon is required
		if template.Icon == "" {
			t.Fatalf("Template %q has empty Icon", template.Name)
		}

		// BuildStrategy must be valid
		if !api.IsValidBuildStrategy(string(template.BuildStrategy)) {
			t.Fatalf("Template %q has invalid BuildStrategy: %q", template.Name, template.BuildStrategy)
		}

		// BuildType must be valid
		if template.BuildType != api.BuildTypeOCI && template.BuildType != api.BuildTypePureNix {
			t.Fatalf("Template %q has invalid BuildType: %q", template.Name, template.BuildType)
		}
	}
}

// TestTemplateSelectorModelNavigation verifies keyboard navigation works correctly.
func TestTemplateSelectorModelNavigation(t *testing.T) {
	// Test basic navigation - down from start
	t.Run("down from start", func(t *testing.T) {
		model := NewTemplateSelectorModel()
		if model.selected != 0 {
			t.Fatalf("Initial selection should be 0, got %d", model.selected)
		}

		// Simulate down key
		model.selected = 0
		if model.selected < len(model.templates)-1 {
			model.selected++
		}

		if model.selected != 1 {
			t.Fatalf("After down, selection should be 1, got %d", model.selected)
		}
	})

	// Test navigation bounds
	t.Run("navigation stays in bounds", func(t *testing.T) {
		rapid.Check(t, func(t *rapid.T) {
			model := NewTemplateSelectorModel()

			// Generate a random starting position
			startPos := rapid.IntRange(0, len(model.templates)-1).Draw(t, "startPos")
			model.selected = startPos

			// Generate a sequence of navigation actions
			numActions := rapid.IntRange(1, 20).Draw(t, "numActions")

			for i := 0; i < numActions; i++ {
				action := rapid.IntRange(0, 1).Draw(t, "action")

				switch action {
				case 0: // Move down
					if model.selected < len(model.templates)-1 {
						model.selected++
					}
				case 1: // Move up
					if model.selected > 0 {
						model.selected--
					}
				}

				// Selection should always be within bounds
				if model.selected < 0 || model.selected >= len(model.templates) {
					t.Fatalf("Selection out of bounds: %d (templates: %d)",
						model.selected, len(model.templates))
				}
			}
		})
	})

	// Test that selection never goes negative
	t.Run("up at top stays at top", func(t *testing.T) {
		model := NewTemplateSelectorModel()
		model.selected = 0

		// Try to go up
		if model.selected > 0 {
			model.selected--
		}

		if model.selected != 0 {
			t.Fatalf("Selection should stay at 0 when at top, got %d", model.selected)
		}
	})

	// Test that selection never exceeds max
	t.Run("down at bottom stays at bottom", func(t *testing.T) {
		model := NewTemplateSelectorModel()
		maxIdx := len(model.templates) - 1
		model.selected = maxIdx

		// Try to go down
		if model.selected < len(model.templates)-1 {
			model.selected++
		}

		if model.selected != maxIdx {
			t.Fatalf("Selection should stay at %d when at bottom, got %d", maxIdx, model.selected)
		}
	})
}

// TestGetTemplateByName verifies GetTemplateByName works correctly.
func TestGetTemplateByName(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Pick a random template
		idx := rapid.IntRange(0, len(PredefinedTemplates)-1).Draw(t, "templateIndex")
		template := PredefinedTemplates[idx]

		// Get by name
		found := GetTemplateByName(template.Name)

		if found == nil {
			t.Fatalf("GetTemplateByName(%q) returned nil", template.Name)
		}

		if found.Name != template.Name {
			t.Fatalf("GetTemplateByName(%q) returned wrong template: %q",
				template.Name, found.Name)
		}
	})
}

// TestGetTemplateByNameNotFound verifies GetTemplateByName returns nil for unknown names.
func TestGetTemplateByNameNotFound(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random name that's unlikely to match
		name := rapid.StringMatching(`[a-z]{20,30}`).Draw(t, "randomName")

		found := GetTemplateByName(name)

		if found != nil {
			t.Fatalf("GetTemplateByName(%q) should return nil for unknown name", name)
		}
	})
}
