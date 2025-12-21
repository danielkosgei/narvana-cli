// Package tui provides the interactive terminal user interface.
package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ToastType represents the type of toast notification.
type ToastType int

const (
	// ToastSuccess indicates a successful operation.
	ToastSuccess ToastType = iota
	// ToastError indicates an error occurred.
	ToastError
	// ToastInfo indicates informational message.
	ToastInfo
)

// DefaultToastDuration is the default duration for toast messages.
const DefaultToastDuration = 5 * time.Second

// ToastModel represents a temporary notification message.
type ToastModel struct {
	Type     ToastType
	Message  string
	Duration time.Duration
	visible  bool

	// Styles
	successStyle lipgloss.Style
	errorStyle   lipgloss.Style
	infoStyle    lipgloss.Style
}

// ToastDismissedMsg is sent when the toast should be dismissed.
type ToastDismissedMsg struct{}

// NewToastModel creates a new toast model.
func NewToastModel(toastType ToastType, message string, duration time.Duration) ToastModel {
	if duration == 0 {
		duration = DefaultToastDuration
	}

	return ToastModel{
		Type:     toastType,
		Message:  message,
		Duration: duration,
		visible:  true,

		successStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("42")).
			Background(lipgloss.Color("22")).
			Padding(0, 1),
		errorStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("196")).
			Background(lipgloss.Color("52")).
			Padding(0, 1),
		infoStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("39")).
			Background(lipgloss.Color("17")).
			Padding(0, 1),
	}
}

// NewSuccessToast creates a success toast.
func NewSuccessToast(message string) ToastModel {
	return NewToastModel(ToastSuccess, "✓ "+message, DefaultToastDuration)
}

// NewErrorToast creates an error toast.
func NewErrorToast(message string) ToastModel {
	return NewToastModel(ToastError, "✗ "+message, DefaultToastDuration)
}

// NewInfoToast creates an info toast.
func NewInfoToast(message string) ToastModel {
	return NewToastModel(ToastInfo, "ℹ "+message, DefaultToastDuration)
}


// Init initializes the toast model and starts the dismiss timer.
func (m ToastModel) Init() tea.Cmd {
	return tea.Tick(m.Duration, func(t time.Time) tea.Msg {
		return ToastDismissedMsg{}
	})
}

// Update handles messages for the toast model.
func (m ToastModel) Update(msg tea.Msg) (ToastModel, tea.Cmd) {
	switch msg.(type) {
	case ToastDismissedMsg:
		m.visible = false
		return m, nil
	}

	return m, nil
}

// View renders the toast.
func (m ToastModel) View() string {
	if !m.visible {
		return ""
	}

	var style lipgloss.Style
	switch m.Type {
	case ToastSuccess:
		style = m.successStyle
	case ToastError:
		style = m.errorStyle
	case ToastInfo:
		style = m.infoStyle
	default:
		style = m.infoStyle
	}

	return style.Render(m.Message)
}

// IsVisible returns true if the toast is currently visible.
func (m ToastModel) IsVisible() bool {
	return m.visible
}

// GetMessage returns the toast message.
func (m ToastModel) GetMessage() string {
	return m.Message
}

// GetType returns the toast type.
func (m ToastModel) GetType() ToastType {
	return m.Type
}

// SetVisible sets the visibility of the toast.
func (m *ToastModel) SetVisible(visible bool) {
	m.visible = visible
}
