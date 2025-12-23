// Package tui provides the interactive terminal user interface.
package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ConfirmOption represents an option in the confirmation dialog.
type ConfirmOption struct {
	Label string
	Value string
}

// ConfirmationDialogModel displays a confirmation dialog for dirty state and destructive actions.
// This implements Requirement 14.7 for dirty state confirmation.
type ConfirmationDialogModel struct {
	Title    string
	Message  string
	Options  []ConfirmOption
	selected int
	visible  bool
	result   string

	// Styles
	titleStyle     lipgloss.Style
	messageStyle   lipgloss.Style
	optionStyle    lipgloss.Style
	selectedStyle  lipgloss.Style
	helpStyle      lipgloss.Style
	containerStyle lipgloss.Style
	warningIcon    string
}

// ConfirmationResultMsg is sent when the user makes a selection.
type ConfirmationResultMsg struct {
	Value     string
	Confirmed bool
}

// DefaultConfirmOptions returns the default options for a dirty state confirmation.
func DefaultConfirmOptions() []ConfirmOption {
	return []ConfirmOption{
		{Label: "Save and Exit", Value: "save"},
		{Label: "Exit Without Saving", Value: "discard"},
		{Label: "Cancel", Value: "cancel"},
	}
}

// SimpleConfirmOptions returns simple yes/no options.
func SimpleConfirmOptions() []ConfirmOption {
	return []ConfirmOption{
		{Label: "Yes", Value: "yes"},
		{Label: "No", Value: "no"},
	}
}

// NewConfirmationDialog creates a new confirmation dialog.
func NewConfirmationDialog(title, message string) ConfirmationDialogModel {
	return ConfirmationDialogModel{
		Title:   title,
		Message: message,
		Options: DefaultConfirmOptions(),
		visible: false,

		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("214")). // Orange/warning color
			MarginBottom(1),
		messageStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			MarginBottom(1),
		optionStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			PaddingLeft(4),
		selectedStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("205")).
			Bold(true).
			PaddingLeft(2),
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1),
		containerStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("214")).
			Padding(1, 2).
			Width(50),
		warningIcon: "⚠️ ",
	}
}

// NewDirtyStateConfirmation creates a confirmation dialog for unsaved changes.
// This is the primary use case for Requirement 14.7.
func NewDirtyStateConfirmation() ConfirmationDialogModel {
	return NewConfirmationDialog(
		"Unsaved Changes",
		"You have unsaved changes. Are you sure you want to exit?",
	)
}

// NewDestructiveActionConfirmation creates a confirmation dialog for destructive actions.
func NewDestructiveActionConfirmation(action, itemName string) ConfirmationDialogModel {
	dialog := NewConfirmationDialog(
		"Confirm "+action,
		"Are you sure you want to "+strings.ToLower(action)+" '"+itemName+"'? This action cannot be undone.",
	)
	dialog.Options = SimpleConfirmOptions()
	return dialog
}

// WithOptions sets custom options for the dialog.
func (m ConfirmationDialogModel) WithOptions(options []ConfirmOption) ConfirmationDialogModel {
	m.Options = options
	m.selected = 0
	return m
}

// Show makes the dialog visible.
func (m ConfirmationDialogModel) Show() ConfirmationDialogModel {
	m.visible = true
	m.selected = 0
	m.result = ""
	return m
}

// Hide hides the dialog.
func (m ConfirmationDialogModel) Hide() ConfirmationDialogModel {
	m.visible = false
	return m
}

// IsVisible returns true if the dialog is visible.
func (m ConfirmationDialogModel) IsVisible() bool {
	return m.visible
}

// GetResult returns the selected option value.
func (m ConfirmationDialogModel) GetResult() string {
	return m.result
}

// GetTitle returns the dialog title.
func (m ConfirmationDialogModel) GetTitle() string {
	return m.Title
}

// GetMessage returns the dialog message.
func (m ConfirmationDialogModel) GetMessage() string {
	return m.Message
}

// GetOptions returns the dialog options.
func (m ConfirmationDialogModel) GetOptions() []ConfirmOption {
	return m.Options
}

// GetSelected returns the currently selected option index.
func (m ConfirmationDialogModel) GetSelected() int {
	return m.selected
}

// Init initializes the confirmation dialog model.
func (m ConfirmationDialogModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the confirmation dialog.
func (m ConfirmationDialogModel) Update(msg tea.Msg) (ConfirmationDialogModel, tea.Cmd) {
	if !m.visible {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.selected > 0 {
				m.selected--
			}
			return m, nil

		case "down", "j":
			if m.selected < len(m.Options)-1 {
				m.selected++
			}
			return m, nil

		case "enter":
			if len(m.Options) > 0 {
				m.result = m.Options[m.selected].Value
				m.visible = false
				return m, func() tea.Msg {
					return ConfirmationResultMsg{
						Value:     m.result,
						Confirmed: m.result != "cancel" && m.result != "no",
					}
				}
			}
			return m, nil

		case "esc":
			// Escape cancels the dialog
			m.result = "cancel"
			m.visible = false
			return m, func() tea.Msg {
				return ConfirmationResultMsg{
					Value:     "cancel",
					Confirmed: false,
				}
			}
		}
	}

	return m, nil
}

// View renders the confirmation dialog.
func (m ConfirmationDialogModel) View() string {
	if !m.visible {
		return ""
	}

	var b strings.Builder

	// Title with warning icon
	b.WriteString(m.titleStyle.Render(m.warningIcon + m.Title))
	b.WriteString("\n\n")

	// Message
	b.WriteString(m.messageStyle.Render(m.Message))
	b.WriteString("\n\n")

	// Options
	for i, opt := range m.Options {
		if i == m.selected {
			b.WriteString(m.selectedStyle.Render("❯ [" + opt.Label + "]"))
		} else {
			b.WriteString(m.optionStyle.Render("  [" + opt.Label + "]"))
		}
		b.WriteString("\n")
	}

	// Help text
	b.WriteString("\n")
	b.WriteString(m.helpStyle.Render("[↑/↓] Navigate  [Enter] Select"))

	return m.containerStyle.Render(b.String())
}

// ShouldShowConfirmation determines if a confirmation dialog should be shown.
// This is a helper function to check dirty state before exiting.
func ShouldShowConfirmation(dirty bool) bool {
	return dirty
}

// HandleEscWithDirtyCheck handles the Esc key press with dirty state checking.
// Returns (shouldShowDialog, dialog) - if shouldShowDialog is true, show the dialog.
// If dirty is false, returns (false, empty dialog) indicating immediate exit is OK.
func HandleEscWithDirtyCheck(dirty bool) (bool, ConfirmationDialogModel) {
	if !dirty {
		return false, ConfirmationDialogModel{}
	}
	return true, NewDirtyStateConfirmation().Show()
}
