// Package tui provides the interactive terminal user interface.
package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/narvanalabs/narvana-cli/internal/api"
)

// ServiceTemplate represents a pre-configured service template.
type ServiceTemplate struct {
	Name          string
	Description   string
	Icon          string
	BuildStrategy api.BuildStrategy
	BuildType     api.BuildType
	DefaultPort   int
	BuildConfig   *api.BuildConfig
}

// PredefinedTemplates contains the built-in service templates.
// These templates provide quick-start configurations for common frameworks.
// Requirements: 13.1, 13.2, 13.5
var PredefinedTemplates = []ServiceTemplate{
	{
		Name:          "Go REST API",
		Description:   "Standard Go REST API service",
		Icon:          "🐹",
		BuildStrategy: api.BuildStrategyAutoGo,
		BuildType:     api.BuildTypePureNix,
		DefaultPort:   8080,
		BuildConfig: &api.BuildConfig{
			EntryPoint: "./cmd/api",
		},
	},
	{
		Name:          "Next.js Web App",
		Description:   "Next.js web application",
		Icon:          "⚛️",
		BuildStrategy: api.BuildStrategyAutoNode,
		BuildType:     api.BuildTypePureNix,
		DefaultPort:   3000,
		BuildConfig: &api.BuildConfig{
			NextJSOptions: &api.NextJSOptions{
				OutputMode: "standalone",
			},
		},
	},
	{
		Name:          "Rust CLI Tool",
		Description:   "Rust command-line application",
		Icon:          "🦀",
		BuildStrategy: api.BuildStrategyAutoRust,
		BuildType:     api.BuildTypePureNix,
		BuildConfig:   &api.BuildConfig{},
	},
	{
		Name:          "FastAPI Service",
		Description:   "Python FastAPI service",
		Icon:          "🐍",
		BuildStrategy: api.BuildStrategyAutoPython,
		BuildType:     api.BuildTypePureNix,
		DefaultPort:   8000,
		BuildConfig: &api.BuildConfig{
			FastAPIOptions: &api.FastAPIOptions{
				AppModule: "main:app",
			},
		},
	},
	{
		Name:          "Django Web App",
		Description:   "Python Django web application",
		Icon:          "🎸",
		BuildStrategy: api.BuildStrategyAutoPython,
		BuildType:     api.BuildTypePureNix,
		DefaultPort:   8000,
		BuildConfig: &api.BuildConfig{
			DjangoOptions: &api.DjangoOptions{
				SettingsModule: "config.settings",
				CollectStatic:  true,
			},
		},
	},
	{
		Name:          "Express.js API",
		Description:   "Node.js Express API service",
		Icon:          "🟢",
		BuildStrategy: api.BuildStrategyAutoNode,
		BuildType:     api.BuildTypePureNix,
		DefaultPort:   3000,
		BuildConfig: &api.BuildConfig{
			StartCommand: "node server.js",
		},
	},
	{
		Name:          "Dockerfile Build",
		Description:   "Build from existing Dockerfile",
		Icon:          "🐳",
		BuildStrategy: api.BuildStrategyDockerfile,
		BuildType:     api.BuildTypeOCI,
		BuildConfig:   &api.BuildConfig{},
	},
	{
		Name:          "Nixpacks Auto",
		Description:   "Auto-detect with Nixpacks",
		Icon:          "📦",
		BuildStrategy: api.BuildStrategyNixpacks,
		BuildType:     api.BuildTypeOCI,
		BuildConfig:   &api.BuildConfig{},
	},
}

// TemplateSelectorModel handles template selection.
type TemplateSelectorModel struct {
	templates []ServiceTemplate
	selected  int
	focused   bool
	cancelled bool
	confirmed bool

	// Styles
	titleStyle       lipgloss.Style
	optionStyle      lipgloss.Style
	selectedStyle    lipgloss.Style
	descriptionStyle lipgloss.Style
	strategyStyle    lipgloss.Style
	helpStyle        lipgloss.Style
	containerStyle   lipgloss.Style
}

// TemplateSelectedMsg is sent when a template is selected.
type TemplateSelectedMsg struct {
	Template ServiceTemplate
}

// TemplateCancelledMsg is sent when template selection is cancelled.
type TemplateCancelledMsg struct{}

// NewTemplateSelectorModel creates a new template selector.
func NewTemplateSelectorModel() TemplateSelectorModel {
	return TemplateSelectorModel{
		templates: PredefinedTemplates,
		selected:  0,
		focused:   true,
		cancelled: false,
		confirmed: false,

		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1),
		optionStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")),
		selectedStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("229")).
			Background(lipgloss.Color("57")),
		descriptionStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Italic(true),
		strategyStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")),
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1),
		containerStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("205")).
			Padding(1, 2),
	}
}

// Init initializes the template selector.
func (m TemplateSelectorModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the template selector.
func (m TemplateSelectorModel) Update(msg tea.Msg) (TemplateSelectorModel, tea.Cmd) {
	if !m.focused || len(m.templates) == 0 {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "j", "down":
			// Move cursor down
			if m.selected < len(m.templates)-1 {
				m.selected++
			}
			return m, nil

		case "k", "up":
			// Move cursor up
			if m.selected > 0 {
				m.selected--
			}
			return m, nil

		case "enter":
			// Confirm selection
			m.confirmed = true
			return m, func() tea.Msg {
				return TemplateSelectedMsg{Template: m.templates[m.selected]}
			}

		case "esc":
			// Cancel selection
			m.cancelled = true
			return m, func() tea.Msg {
				return TemplateCancelledMsg{}
			}
		}
	}

	return m, nil
}

// View renders the template selector.
func (m TemplateSelectorModel) View() string {
	var b strings.Builder

	// Title
	b.WriteString(m.titleStyle.Render("Quick Start Templates"))
	b.WriteString("\n\n")

	// Options
	if len(m.templates) == 0 {
		b.WriteString("No templates available")
	} else {
		for i, template := range m.templates {
			cursor := "  "
			if i == m.selected {
				cursor = "❯ "
			}

			// Template line with icon and name
			line := cursor + template.Icon + " " + template.Name
			if i == m.selected {
				b.WriteString(m.selectedStyle.Render(line))
				// Show description and strategy for selected item
				b.WriteString("\n")
				b.WriteString("    ")
				b.WriteString(m.descriptionStyle.Render(template.Description))
				b.WriteString("\n")
				b.WriteString("    ")
				strategyInfo := "Strategy: " + string(template.BuildStrategy) + ", Type: " + string(template.BuildType)
				b.WriteString(m.strategyStyle.Render(strategyInfo))
			} else {
				b.WriteString(m.optionStyle.Render(line))
			}
			b.WriteString("\n")
		}
	}

	// Help
	b.WriteString("\n")
	b.WriteString(m.helpStyle.Render("↑/k up • ↓/j down • enter select • esc cancel"))

	return m.containerStyle.Render(b.String())
}

// Selected returns the currently selected template.
func (m TemplateSelectorModel) Selected() ServiceTemplate {
	if len(m.templates) == 0 {
		return ServiceTemplate{}
	}
	return m.templates[m.selected]
}

// IsConfirmed returns true if a template was confirmed.
func (m TemplateSelectorModel) IsConfirmed() bool {
	return m.confirmed
}

// IsCancelled returns true if selection was cancelled.
func (m TemplateSelectorModel) IsCancelled() bool {
	return m.cancelled
}

// IsFocused returns true if the selector is focused.
func (m TemplateSelectorModel) IsFocused() bool {
	return m.focused
}

// SetFocused sets the focus state.
func (m *TemplateSelectorModel) SetFocused(focused bool) {
	m.focused = focused
}

// SetSelected sets the selected template by index.
func (m *TemplateSelectorModel) SetSelected(idx int) {
	if idx >= 0 && idx < len(m.templates) {
		m.selected = idx
	}
}

// GetSelectedIndex returns the current selection index.
func (m TemplateSelectorModel) GetSelectedIndex() int {
	return m.selected
}

// GetTemplates returns the list of available templates.
func (m TemplateSelectorModel) GetTemplates() []ServiceTemplate {
	return m.templates
}

// GetTemplateByName returns a template by name, or nil if not found.
func GetTemplateByName(name string) *ServiceTemplate {
	for _, t := range PredefinedTemplates {
		if t.Name == name {
			return &t
		}
	}
	return nil
}

// ApplyTemplate populates form state from a template.
// This implements Requirement 13.3.
func ApplyTemplate(template ServiceTemplate, state *AddServiceFormState) {
	if state == nil {
		return
	}

	// Apply build strategy
	state.BuildStrategy = template.BuildStrategy

	// Apply build type
	state.BuildType = template.BuildType

	// Apply default port
	state.DefaultPort = template.DefaultPort

	// Deep copy build config to avoid modifying the template
	if template.BuildConfig != nil {
		state.BuildConfig = copyBuildConfig(template.BuildConfig)
	} else {
		state.BuildConfig = &api.BuildConfig{}
	}

	// Clear any previous detection results since we're using a template
	state.DetectionResult = nil
	state.DetectionError = nil

	// Clear validation errors
	state.ValidationErrors = make(map[string]string)
}

// copyBuildConfig creates a deep copy of a BuildConfig.
func copyBuildConfig(src *api.BuildConfig) *api.BuildConfig {
	if src == nil {
		return nil
	}

	dst := &api.BuildConfig{
		BuildCommand:   src.BuildCommand,
		StartCommand:   src.StartCommand,
		EntryPoint:     src.EntryPoint,
		BuildTimeout:   src.BuildTimeout,
		GoVersion:      src.GoVersion,
		CGOEnabled:     src.CGOEnabled,
		NodeVersion:    src.NodeVersion,
		PackageManager: src.PackageManager,
		RustEdition:    src.RustEdition,
		PythonVersion:  src.PythonVersion,
		AutoRetryAsOCI: src.AutoRetryAsOCI,
	}

	// Copy NextJSOptions
	if src.NextJSOptions != nil {
		dst.NextJSOptions = &api.NextJSOptions{
			OutputMode:     src.NextJSOptions.OutputMode,
			BasePath:       src.NextJSOptions.BasePath,
			AssetPrefix:    src.NextJSOptions.AssetPrefix,
			ImageOptimizer: src.NextJSOptions.ImageOptimizer,
		}
	}

	// Copy DjangoOptions
	if src.DjangoOptions != nil {
		dst.DjangoOptions = &api.DjangoOptions{
			SettingsModule: src.DjangoOptions.SettingsModule,
			StaticRoot:     src.DjangoOptions.StaticRoot,
			CollectStatic:  src.DjangoOptions.CollectStatic,
			Migrations:     src.DjangoOptions.Migrations,
		}
	}

	// Copy FastAPIOptions
	if src.FastAPIOptions != nil {
		dst.FastAPIOptions = &api.FastAPIOptions{
			AppModule: src.FastAPIOptions.AppModule,
			Workers:   src.FastAPIOptions.Workers,
		}
	}

	// Copy ExtraNixPackages
	if len(src.ExtraNixPackages) > 0 {
		dst.ExtraNixPackages = make([]string, len(src.ExtraNixPackages))
		copy(dst.ExtraNixPackages, src.ExtraNixPackages)
	}

	// Copy EnvironmentVars
	if len(src.EnvironmentVars) > 0 {
		dst.EnvironmentVars = make(map[string]string)
		for k, v := range src.EnvironmentVars {
			dst.EnvironmentVars[k] = v
		}
	}

	return dst
}
