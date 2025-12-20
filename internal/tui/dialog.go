// Package tui provides the interactive terminal user interface.
package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// DialogType represents the type of dialog.
type DialogType int

const (
	// DialogConfirm is a confirmation dialog with yes/no options.
	DialogConfirm DialogType = iota
	// DialogInfo is an informational dialog with just an OK option.
	DialogInfo
	// DialogError is an error dialog with just an OK option.
	DialogError
)

// DialogModel represents a modal dialog for confirmations.
type DialogModel struct {
	Type      DialogType
	Title     string
	Message   string
	confirmed bool
	cancelled bool

	// Styles
	titleStyle     lipgloss.Style
	messageStyle   lipgloss.Style
	buttonStyle    lipgloss.Style
	helpStyle      lipgloss.Style
	containerStyle lipgloss.Style
	errorStyle     lipgloss.Style
}

// DialogConfirmedMsg is sent when the dialog is confirmed.
type DialogConfirmedMsg struct{}

// DialogCancelledMsg is sent when the dialog is cancelled.
type DialogCancelledMsg struct{}

// NewDialogModel creates a new dialog model.
func NewDialogModel(dialogType DialogType, title, message string) DialogModel {
	return DialogModel{
		Type:      dialogType,
		Title:     title,
		Message:   message,
		confirmed: false,
		cancelled: false,

		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1),
		messageStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			MarginBottom(1),
		buttonStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")),
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1),
		containerStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("205")).
			Padding(1, 2).
			Width(50),
		errorStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("196")),
	}
}

// NewConfirmDialog creates a confirmation dialog.
func NewConfirmDialog(title, message string) DialogModel {
	return NewDialogModel(DialogConfirm, title, message)
}

// NewInfoDialog creates an informational dialog.
func NewInfoDialog(title, message string) DialogModel {
	return NewDialogModel(DialogInfo, title, message)
}

// NewErrorDialog creates an error dialog.
func NewErrorDialog(title, message string) DialogModel {
	d := NewDialogModel(DialogError, title, message)
	d.titleStyle = d.errorStyle
	return d
}


// Init initializes the dialog model.
func (m DialogModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the dialog model.
func (m DialogModel) Update(msg tea.Msg) (DialogModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "y", "Y", "enter":
			// Confirm the dialog
			m.confirmed = true
			return m, func() tea.Msg {
				return DialogConfirmedMsg{}
			}

		case "n", "N", "esc":
			// Cancel the dialog (only for confirm dialogs)
			if m.Type == DialogConfirm {
				m.cancelled = true
				return m, func() tea.Msg {
					return DialogCancelledMsg{}
				}
			}
			// For info/error dialogs, any key dismisses
			m.confirmed = true
			return m, func() tea.Msg {
				return DialogConfirmedMsg{}
			}
		}
	}

	return m, nil
}

// View renders the dialog.
func (m DialogModel) View() string {
	var b strings.Builder

	// Title
	title := m.Title
	if m.Type == DialogError {
		title = m.errorStyle.Render(title)
	} else {
		title = m.titleStyle.Render(title)
	}
	b.WriteString(title)
	b.WriteString("\n\n")

	// Message
	b.WriteString(m.messageStyle.Render(m.Message))
	b.WriteString("\n")

	// Help text based on dialog type
	switch m.Type {
	case DialogConfirm:
		b.WriteString(m.helpStyle.Render("y/Enter confirm • n/Esc cancel"))
	case DialogInfo, DialogError:
		b.WriteString(m.helpStyle.Render("Enter/Esc to dismiss"))
	}

	return m.containerStyle.Render(b.String())
}

// IsConfirmed returns true if the dialog was confirmed.
func (m DialogModel) IsConfirmed() bool {
	return m.confirmed
}

// IsCancelled returns true if the dialog was cancelled.
func (m DialogModel) IsCancelled() bool {
	return m.cancelled
}

// GetTitle returns the dialog title.
func (m DialogModel) GetTitle() string {
	return m.Title
}

// GetMessage returns the dialog message.
func (m DialogModel) GetMessage() string {
	return m.Message
}

// GetType returns the dialog type.
func (m DialogModel) GetType() DialogType {
	return m.Type
}
