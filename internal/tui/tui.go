// Package tui provides the interactive terminal user interface.
package tui

import (
	"context"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/narvanalabs/narvana-cli/internal/api"
)

// Model represents the main TUI model that manages all views.
type Model struct {
	apiClient api.Client
	viewState ViewState
	width     int
	height    int

	// Sub-models
	dashboard DashboardModel
	appDetail AppDetailModel
	logViewer LogViewerModel

	// Refresh ticker
	refreshInterval time.Duration
}

// refreshMsg is sent periodically to refresh data.
type refreshMsg struct{}

// NewModel creates a new main TUI model.
func NewModel(client api.Client) Model {
	return Model{
		apiClient:       client,
		viewState:       ViewDashboard,
		dashboard:       NewDashboard(client),
		refreshInterval: 30 * time.Second, // Refresh every 30 seconds
	}
}

// Init initializes the main TUI model.
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.dashboard.Init(),
		m.scheduleRefresh(),
	)
}

// scheduleRefresh schedules a periodic refresh.
func (m Model) scheduleRefresh() tea.Cmd {
	return tea.Tick(m.refreshInterval, func(t time.Time) tea.Msg {
		return refreshMsg{}
	})
}

// Update handles messages for the main TUI model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// Forward to current view
		return m.forwardToCurrentView(msg)

	case refreshMsg:
		// Refresh data in the current view
		cmds = append(cmds, m.scheduleRefresh())
		return m.handleRefresh(cmds)

	case openAppDetailMsg:
		// Navigate to app detail view
		m.viewState = ViewAppDetail
		m.appDetail = NewAppDetail(msg.app, m.apiClient)
		return m, m.appDetail.Init()

	case openLogViewerMsg:
		// Navigate to log viewer
		m.viewState = ViewLogs
		m.logViewer = NewLogViewerModel(msg.appName, m.apiClient)
		return m, m.logViewer.Init()

	case backToDashboardMsg, backFromLogsMsg:
		// Navigate back to dashboard
		m.viewState = ViewDashboard
		// Refresh dashboard data when returning
		m.dashboard.loading = true
		m.dashboard.err = nil
		return m, tea.Batch(m.dashboard.spinner.Tick, m.dashboard.loadApps())
	}

	// Forward other messages to the current view
	return m.forwardToCurrentView(msg)
}

// forwardToCurrentView forwards a message to the current view.
func (m Model) forwardToCurrentView(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m.viewState {
	case ViewDashboard:
		newDashboard, cmd := m.dashboard.Update(msg)
		m.dashboard = newDashboard.(DashboardModel)
		return m, cmd

	case ViewAppDetail:
		newAppDetail, cmd := m.appDetail.Update(msg)
		m.appDetail = newAppDetail.(AppDetailModel)
		return m, cmd

	case ViewLogs:
		newLogViewer, cmd := m.logViewer.Update(msg)
		m.logViewer = newLogViewer.(LogViewerModel)
		return m, cmd
	}

	return m, nil
}

// handleRefresh handles the refresh message based on current view.
func (m Model) handleRefresh(cmds []tea.Cmd) (tea.Model, tea.Cmd) {
	switch m.viewState {
	case ViewDashboard:
		// Only refresh if not already loading
		if !m.dashboard.loading {
			cmds = append(cmds, m.dashboard.loadApps())
		}

	case ViewAppDetail:
		// Only refresh if not already loading
		if !m.appDetail.loading {
			cmds = append(cmds, m.appDetail.loadServices())
		}

	case ViewLogs:
		// Only refresh if not already loading
		if !m.logViewer.loading {
			cmds = append(cmds, m.logViewer.loadLogs())
		}
	}

	return m, tea.Batch(cmds...)
}

// View renders the current view.
func (m Model) View() string {
	switch m.viewState {
	case ViewDashboard:
		return m.dashboard.View()
	case ViewAppDetail:
		return m.appDetail.View()
	case ViewLogs:
		return m.logViewer.View()
	default:
		return m.dashboard.View()
	}
}

// Run starts the TUI application.
func Run(client api.Client) error {
	model := NewModel(client)
	p := tea.NewProgram(model, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

// RunWithContext starts the TUI application with a context for cancellation.
func RunWithContext(ctx context.Context, client api.Client) error {
	model := NewModel(client)
	p := tea.NewProgram(model, tea.WithAltScreen(), tea.WithContext(ctx))
	_, err := p.Run()
	return err
}
