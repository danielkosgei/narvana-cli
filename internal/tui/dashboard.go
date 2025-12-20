// Package tui provides the interactive terminal user interface.
package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// DashboardModel represents the main TUI dashboard.
type DashboardModel struct {
	style lipgloss.Style
}

// NewDashboard creates a new dashboard model.
func NewDashboard() DashboardModel {
	return DashboardModel{
		style: lipgloss.NewStyle(),
	}
}

// Init initializes the dashboard model.
func (m DashboardModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the dashboard.
func (m DashboardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

// View renders the dashboard.
func (m DashboardModel) View() string {
	return "Narvana Dashboard"
}
