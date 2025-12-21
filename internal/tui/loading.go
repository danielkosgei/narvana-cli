// Package tui provides the interactive terminal user interface.
package tui

import (
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// LoadingModel represents a loading indicator overlay.
type LoadingModel struct {
	spinner spinner.Model
	message string
	visible bool

	// Styles
	containerStyle lipgloss.Style
	messageStyle   lipgloss.Style
}

// NewLoadingModel creates a new loading model.
func NewLoadingModel(message string) LoadingModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return LoadingModel{
		spinner: s,
		message: message,
		visible: true,

		containerStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("205")).
			Padding(1, 2).
			Align(lipgloss.Center),
		messageStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			MarginLeft(1),
	}
}

// Init initializes the loading model.
func (m LoadingModel) Init() tea.Cmd {
	return m.spinner.Tick
}

// Update handles messages for the loading model.
func (m LoadingModel) Update(msg tea.Msg) (LoadingModel, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

// View renders the loading indicator.
func (m LoadingModel) View() string {
	if !m.visible {
		return ""
	}

	content := m.spinner.View() + m.messageStyle.Render(m.message)
	return m.containerStyle.Render(content)
}

// IsVisible returns true if the loading indicator is visible.
func (m LoadingModel) IsVisible() bool {
	return m.visible
}

// SetVisible sets the visibility of the loading indicator.
func (m *LoadingModel) SetVisible(visible bool) {
	m.visible = visible
}

// SetMessage sets the loading message.
func (m *LoadingModel) SetMessage(message string) {
	m.message = message
}

// GetMessage returns the loading message.
func (m LoadingModel) GetMessage() string {
	return m.message
}
