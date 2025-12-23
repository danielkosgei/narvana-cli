// Package tui provides the interactive terminal user interface.
package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/narvanalabs/narvana-cli/internal/api"
)

// EntryPointSelectorModel handles entry point selection for multi-binary projects.
// Implements Requirements 10.1, 10.2 - Display list of entry points and handle selection.
type EntryPointSelectorModel struct {
	entryPoints []string
	selected    int
	focused     bool
	cancelled   bool
	confirmed   bool

	// Styles
	titleStyle       lipgloss.Style
	optionStyle      lipgloss.Style
	selectedStyle    lipgloss.Style
	descriptionStyle lipgloss.Style
	helpStyle        lipgloss.Style
	containerStyle   lipgloss.Style
}

// EntryPointSelectedMsg is sent when an entry point is selected.
type EntryPointSelectedMsg struct {
	EntryPoint string
}

// EntryPointCancelledMsg is sent when entry point selection is cancelled.
type EntryPointCancelledMsg struct{}

// NewEntryPointSelectorModel creates a new entry point selector.
func NewEntryPointSelectorModel(entryPoints []string) EntryPointSelectorModel {
	return EntryPointSelectorModel{
		entryPoints: entryPoints,
		selected:    0,
		focused:     true,
		cancelled:   false,
		confirmed:   false,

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


// Init initializes the entry point selector.
func (m EntryPointSelectorModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the entry point selector.
func (m EntryPointSelectorModel) Update(msg tea.Msg) (EntryPointSelectorModel, tea.Cmd) {
	if !m.focused || len(m.entryPoints) == 0 {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "j", "down":
			// Move cursor down
			if m.selected < len(m.entryPoints)-1 {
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
				return EntryPointSelectedMsg{EntryPoint: m.entryPoints[m.selected]}
			}

		case "esc":
			// Cancel selection
			m.cancelled = true
			return m, func() tea.Msg {
				return EntryPointCancelledMsg{}
			}
		}
	}

	return m, nil
}

// View renders the entry point selector.
func (m EntryPointSelectorModel) View() string {
	var b strings.Builder

	// Title
	b.WriteString(m.titleStyle.Render("Multiple Entry Points Detected"))
	b.WriteString("\n\n")
	b.WriteString(m.descriptionStyle.Render("Select the binary to build:"))
	b.WriteString("\n\n")

	// Options
	if len(m.entryPoints) == 0 {
		b.WriteString("No entry points available")
	} else {
		for i, entryPoint := range m.entryPoints {
			cursor := "  "
			if i == m.selected {
				cursor = "❯ "
			}

			// Extract the name from the path for display
			name := extractEntryPointName(entryPoint)
			line := cursor + name

			if i == m.selected {
				b.WriteString(m.selectedStyle.Render(line))
				// Show full path for selected item
				b.WriteString("\n")
				b.WriteString("    ")
				b.WriteString(m.descriptionStyle.Render(entryPoint))
			} else {
				b.WriteString(m.optionStyle.Render(line))
			}
			b.WriteString("\n")
		}
	}

	// Help
	b.WriteString("\n")
	b.WriteString(m.helpStyle.Render("[↑/k] up • [↓/j] down • [enter] select • [esc] cancel"))

	return m.containerStyle.Render(b.String())
}

// extractEntryPointName extracts a display name from an entry point path.
// For example: "./cmd/api" -> "api", "main.go" -> "main"
func extractEntryPointName(entryPoint string) string {
	if entryPoint == "" {
		return ""
	}

	// Remove leading "./" if present
	name := strings.TrimPrefix(entryPoint, "./")

	// Split by "/" and get the last part
	parts := strings.Split(name, "/")
	if len(parts) > 0 {
		name = parts[len(parts)-1]
	}

	// Remove common extensions
	name = strings.TrimSuffix(name, ".go")
	name = strings.TrimSuffix(name, ".py")
	name = strings.TrimSuffix(name, ".rs")
	name = strings.TrimSuffix(name, ".js")
	name = strings.TrimSuffix(name, ".ts")

	return name
}

// Selected returns the currently selected entry point.
func (m EntryPointSelectorModel) Selected() string {
	if len(m.entryPoints) == 0 {
		return ""
	}
	return m.entryPoints[m.selected]
}

// IsConfirmed returns true if an entry point was confirmed.
func (m EntryPointSelectorModel) IsConfirmed() bool {
	return m.confirmed
}

// IsCancelled returns true if selection was cancelled.
func (m EntryPointSelectorModel) IsCancelled() bool {
	return m.cancelled
}

// IsFocused returns true if the selector is focused.
func (m EntryPointSelectorModel) IsFocused() bool {
	return m.focused
}

// SetFocused sets the focus state.
func (m *EntryPointSelectorModel) SetFocused(focused bool) {
	m.focused = focused
}

// SetSelected sets the selected entry point by value.
func (m *EntryPointSelectorModel) SetSelected(entryPoint string) {
	for i, ep := range m.entryPoints {
		if ep == entryPoint {
			m.selected = i
			return
		}
	}
}

// GetSelectedIndex returns the current selection index.
func (m EntryPointSelectorModel) GetSelectedIndex() int {
	return m.selected
}

// GetEntryPoints returns the list of available entry points.
func (m EntryPointSelectorModel) GetEntryPoints() []string {
	return m.entryPoints
}

// HasMultipleEntryPoints returns true if there are multiple entry points.
func (m EntryPointSelectorModel) HasMultipleEntryPoints() bool {
	return len(m.entryPoints) > 1
}

// ShouldAutoSelect returns true if there is exactly one entry point
// and it should be auto-selected without prompting.
// Implements Requirement 10.5 - Auto-select single entry point.
func ShouldAutoSelect(entryPoints []string) bool {
	return len(entryPoints) == 1
}

// AutoSelectEntryPoint returns the entry point if there is exactly one,
// otherwise returns an empty string.
// Implements Requirement 10.5 - Auto-select single entry point.
func AutoSelectEntryPoint(entryPoints []string) string {
	if len(entryPoints) == 1 {
		return entryPoints[0]
	}
	return ""
}

// PopulateEntryPointInBuildConfig sets the entry point in the build config.
// Implements Requirement 10.4 - Populate entry_point field in BuildConfig.
func PopulateEntryPointInBuildConfig(state *AddServiceFormState, entryPoint string) {
	if state == nil {
		return
	}

	state.SelectedEntryPoint = entryPoint

	if state.BuildConfig == nil {
		state.BuildConfig = &api.BuildConfig{}
	}
	state.BuildConfig.EntryPoint = entryPoint
}
