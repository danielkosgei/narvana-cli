// Package tui provides the interactive terminal user interface.
package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// SelectOption represents a single option in a select list.
type SelectOption struct {
	Label string
	Value string
}

// SelectModel represents a selection list for choosing from options.
type SelectModel struct {
	Title     string
	Options   []SelectOption
	cursor    int
	selected  bool
	cancelled bool

	// Styles
	titleStyle    lipgloss.Style
	optionStyle   lipgloss.Style
	selectedStyle lipgloss.Style
	helpStyle     lipgloss.Style
	containerStyle lipgloss.Style
}

// SelectSelectedMsg is sent when an option is selected.
type SelectSelectedMsg struct {
	Option SelectOption
}

// SelectCancelledMsg is sent when selection is cancelled.
type SelectCancelledMsg struct{}

// NewSelectModel creates a new select model.
func NewSelectModel(title string, options []SelectOption) SelectModel {
	return SelectModel{
		Title:     title,
		Options:   options,
		cursor:    0,
		selected:  false,
		cancelled: false,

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
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1),
		containerStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("205")).
			Padding(1, 2),
	}
}


// Init initializes the select model.
func (m SelectModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the select model.
func (m SelectModel) Update(msg tea.Msg) (SelectModel, tea.Cmd) {
	if len(m.Options) == 0 {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "j", "down":
			// Move cursor down
			if m.cursor < len(m.Options)-1 {
				m.cursor++
			}
			return m, nil

		case "k", "up":
			// Move cursor up
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil

		case "enter":
			// Select the current option
			m.selected = true
			return m, func() tea.Msg {
				return SelectSelectedMsg{Option: m.Options[m.cursor]}
			}

		case "esc":
			// Cancel selection
			m.cancelled = true
			return m, func() tea.Msg {
				return SelectCancelledMsg{}
			}
		}
	}

	return m, nil
}

// View renders the select list.
func (m SelectModel) View() string {
	var b strings.Builder

	// Title
	b.WriteString(m.titleStyle.Render(m.Title))
	b.WriteString("\n\n")

	// Options
	if len(m.Options) == 0 {
		b.WriteString("No options available")
	} else {
		for i, opt := range m.Options {
			cursor := "  "
			if i == m.cursor {
				cursor = "> "
			}

			line := cursor + opt.Label
			if i == m.cursor {
				b.WriteString(m.selectedStyle.Render(line))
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

// Selected returns the currently selected option.
func (m SelectModel) Selected() SelectOption {
	if len(m.Options) == 0 {
		return SelectOption{}
	}
	return m.Options[m.cursor]
}

// IsSelected returns true if an option was selected.
func (m SelectModel) IsSelected() bool {
	return m.selected
}

// IsCancelled returns true if selection was cancelled.
func (m SelectModel) IsCancelled() bool {
	return m.cancelled
}

// GetCursor returns the current cursor position.
func (m SelectModel) GetCursor() int {
	return m.cursor
}

// SetCursor sets the cursor position.
func (m *SelectModel) SetCursor(cursor int) {
	if cursor >= 0 && cursor < len(m.Options) {
		m.cursor = cursor
	}
}

// GetTitle returns the select title.
func (m SelectModel) GetTitle() string {
	return m.Title
}

// GetOptions returns the options.
func (m SelectModel) GetOptions() []SelectOption {
	return m.Options
}
