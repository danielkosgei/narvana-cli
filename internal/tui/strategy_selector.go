// Package tui provides the interactive terminal user interface.
package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/narvanalabs/narvana-cli/internal/api"
)

// BuildStrategySelectorModel handles build strategy selection.
type BuildStrategySelectorModel struct {
	strategies   []api.BuildStrategy
	descriptions map[api.BuildStrategy]string
	selected     int
	focused      bool
	cancelled    bool
	confirmed    bool

	// Styles
	titleStyle       lipgloss.Style
	optionStyle      lipgloss.Style
	selectedStyle    lipgloss.Style
	descriptionStyle lipgloss.Style
	helpStyle        lipgloss.Style
	containerStyle   lipgloss.Style
}

// StrategySelectedMsg is sent when a strategy is selected.
type StrategySelectedMsg struct {
	Strategy api.BuildStrategy
}

// StrategyCancelledMsg is sent when strategy selection is cancelled.
type StrategyCancelledMsg struct{}

// NewBuildStrategySelectorModel creates a new build strategy selector.
func NewBuildStrategySelectorModel() BuildStrategySelectorModel {
	return BuildStrategySelectorModel{
		strategies:   api.ValidBuildStrategies(),
		descriptions: api.BuildStrategyDescriptions(),
		selected:     0,
		focused:      true,
		cancelled:    false,
		confirmed:    false,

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
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1),
		containerStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("205")).
			Padding(1, 2),
	}
}


// Init initializes the build strategy selector.
func (m BuildStrategySelectorModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the build strategy selector.
func (m BuildStrategySelectorModel) Update(msg tea.Msg) (BuildStrategySelectorModel, tea.Cmd) {
	if !m.focused || len(m.strategies) == 0 {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "j", "down":
			// Move cursor down
			if m.selected < len(m.strategies)-1 {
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
				return StrategySelectedMsg{Strategy: m.strategies[m.selected]}
			}

		case "esc":
			// Cancel selection
			m.cancelled = true
			return m, func() tea.Msg {
				return StrategyCancelledMsg{}
			}
		}
	}

	return m, nil
}

// View renders the build strategy selector.
func (m BuildStrategySelectorModel) View() string {
	var b strings.Builder

	// Title
	b.WriteString(m.titleStyle.Render("Select Build Strategy"))
	b.WriteString("\n\n")

	// Options
	if len(m.strategies) == 0 {
		b.WriteString("No strategies available")
	} else {
		for i, strategy := range m.strategies {
			cursor := "  "
			if i == m.selected {
				cursor = "> "
			}

			line := cursor + string(strategy)
			if i == m.selected {
				b.WriteString(m.selectedStyle.Render(line))
				// Show description for selected item
				if desc, ok := m.descriptions[strategy]; ok {
					b.WriteString("\n")
					b.WriteString("    ")
					b.WriteString(m.descriptionStyle.Render(desc))
				}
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

// Selected returns the currently selected strategy.
func (m BuildStrategySelectorModel) Selected() api.BuildStrategy {
	if len(m.strategies) == 0 {
		return api.BuildStrategyFlake // Default
	}
	return m.strategies[m.selected]
}

// IsConfirmed returns true if a strategy was confirmed.
func (m BuildStrategySelectorModel) IsConfirmed() bool {
	return m.confirmed
}

// IsCancelled returns true if selection was cancelled.
func (m BuildStrategySelectorModel) IsCancelled() bool {
	return m.cancelled
}

// IsFocused returns true if the selector is focused.
func (m BuildStrategySelectorModel) IsFocused() bool {
	return m.focused
}

// SetFocused sets the focus state.
func (m *BuildStrategySelectorModel) SetFocused(focused bool) {
	m.focused = focused
}

// SetSelected sets the selected strategy by value.
func (m *BuildStrategySelectorModel) SetSelected(strategy api.BuildStrategy) {
	for i, s := range m.strategies {
		if s == strategy {
			m.selected = i
			return
		}
	}
}

// GetSelectedIndex returns the current selection index.
func (m BuildStrategySelectorModel) GetSelectedIndex() int {
	return m.selected
}

// GetStrategies returns the list of available strategies.
func (m BuildStrategySelectorModel) GetStrategies() []api.BuildStrategy {
	return m.strategies
}

// GetDescription returns the description for a strategy.
func (m BuildStrategySelectorModel) GetDescription(strategy api.BuildStrategy) string {
	return m.descriptions[strategy]
}

// ValidateBuildStrategy validates if a string is a valid build strategy.
func ValidateBuildStrategy(s string) bool {
	return api.IsValidBuildStrategy(s)
}


// StrategyFormField represents a form field for strategy-specific configuration.
type StrategyFormField struct {
	Label       string
	Placeholder string
	Required    bool
	FieldType   string // "text", "select", "checkbox"
	Options     []string // For select fields
	Default     string
}

// GetStrategyFields returns the strategy-specific form fields for a given build strategy.
// This implements Requirements 2.1, 2.2, 2.3, 2.4.
func GetStrategyFields(strategy api.BuildStrategy) []StrategyFormField {
	switch strategy {
	case api.BuildStrategyAutoGo:
		// Go-specific fields (Requirement 2.1)
		return []StrategyFormField{
			{
				Label:       "Go Version",
				Placeholder: "1.21 (default)",
				Required:    false,
				FieldType:   "text",
				Default:     "1.21",
			},
			{
				Label:       "Entry Point",
				Placeholder: "./cmd/api",
				Required:    false,
				FieldType:   "text",
			},
			{
				Label:       "CGO Enabled",
				Placeholder: "false",
				Required:    false,
				FieldType:   "checkbox",
				Default:     "false",
			},
		}

	case api.BuildStrategyAutoNode:
		// Node.js-specific fields (Requirement 2.2)
		return []StrategyFormField{
			{
				Label:       "Node Version",
				Placeholder: "20 (default)",
				Required:    false,
				FieldType:   "text",
				Default:     "20",
			},
			{
				Label:       "Package Manager",
				Placeholder: "npm",
				Required:    false,
				FieldType:   "select",
				Options:     []string{"npm", "yarn", "pnpm"},
				Default:     "npm",
			},
			{
				Label:       "Build Command",
				Placeholder: "npm run build",
				Required:    false,
				FieldType:   "text",
			},
			{
				Label:       "Start Command",
				Placeholder: "npm start",
				Required:    false,
				FieldType:   "text",
			},
		}

	case api.BuildStrategyAutoRust:
		// Rust-specific fields (Requirement 2.3)
		return []StrategyFormField{
			{
				Label:       "Rust Edition",
				Placeholder: "2021 (default)",
				Required:    false,
				FieldType:   "select",
				Options:     []string{"2018", "2021"},
				Default:     "2021",
			},
			{
				Label:       "Entry Point",
				Placeholder: "binary name",
				Required:    false,
				FieldType:   "text",
			},
		}

	case api.BuildStrategyAutoPython:
		// Python-specific fields (Requirement 2.4)
		return []StrategyFormField{
			{
				Label:       "Python Version",
				Placeholder: "3.11 (default)",
				Required:    false,
				FieldType:   "text",
				Default:     "3.11",
			},
			{
				Label:       "Entry Point",
				Placeholder: "main:app",
				Required:    false,
				FieldType:   "text",
			},
		}

	case api.BuildStrategyDockerfile:
		// Dockerfile-specific fields
		return []StrategyFormField{
			{
				Label:       "Dockerfile Path",
				Placeholder: "Dockerfile (default)",
				Required:    false,
				FieldType:   "text",
				Default:     "Dockerfile",
			},
			{
				Label:       "Build Context",
				Placeholder: ". (default)",
				Required:    false,
				FieldType:   "text",
				Default:     ".",
			},
		}

	case api.BuildStrategyNixpacks:
		// Nixpacks-specific fields
		return []StrategyFormField{
			{
				Label:       "Build Command",
				Placeholder: "auto-detected",
				Required:    false,
				FieldType:   "text",
			},
			{
				Label:       "Start Command",
				Placeholder: "auto-detected",
				Required:    false,
				FieldType:   "text",
			},
		}

	case api.BuildStrategyFlake:
		// Flake-specific fields
		return []StrategyFormField{
			{
				Label:       "Flake Output",
				Placeholder: "packages.x86_64-linux.default",
				Required:    false,
				FieldType:   "text",
				Default:     "packages.x86_64-linux.default",
			},
		}

	case api.BuildStrategyAuto:
		// Auto-detect has no specific fields - detection will determine them
		return []StrategyFormField{}

	default:
		return []StrategyFormField{}
	}
}

// RequiresOCIBuildType returns true if the strategy requires OCI build type.
// This implements Requirement 2.8.
func RequiresOCIBuildType(strategy api.BuildStrategy) bool {
	switch strategy {
	case api.BuildStrategyDockerfile, api.BuildStrategyNixpacks:
		return true
	default:
		return false
	}
}

// EnforceBuildType returns the enforced build type for a strategy.
// If the strategy requires a specific build type, it returns that type.
// Otherwise, it returns the provided build type unchanged.
func EnforceBuildType(strategy api.BuildStrategy, buildType api.BuildType) api.BuildType {
	if RequiresOCIBuildType(strategy) {
		return api.BuildTypeOCI
	}
	return buildType
}

// GetDefaultBuildType returns the default build type for a strategy.
func GetDefaultBuildType(strategy api.BuildStrategy) api.BuildType {
	if RequiresOCIBuildType(strategy) {
		return api.BuildTypeOCI
	}
	return api.BuildTypePureNix
}

// IsBuildTypeEditable returns true if the build type can be changed for the strategy.
func IsBuildTypeEditable(strategy api.BuildStrategy) bool {
	return !RequiresOCIBuildType(strategy)
}
