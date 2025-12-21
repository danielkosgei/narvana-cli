// Package tui provides the interactive terminal user interface.
package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/narvanalabs/narvana-cli/internal/api"
)

// RollbackModel represents the rollback view for selecting a deployment to rollback to.
type RollbackModel struct {
	appName     string
	deployments []api.Deployment
	cursor      int
	loading     bool
	err         error
	width       int
	height      int
	apiClient   api.Client
	spinner     spinner.Model

	// Styles
	titleStyle      lipgloss.Style
	headerStyle     lipgloss.Style
	selectedStyle   lipgloss.Style
	normalStyle     lipgloss.Style
	statusSucceeded lipgloss.Style
	statusFailed    lipgloss.Style
	statusPending   lipgloss.Style
	helpStyle       lipgloss.Style
	errorStyle      lipgloss.Style
	containerStyle  lipgloss.Style
}

// deploymentsLoadedMsg is sent when deployments are loaded from the API.
type deploymentsLoadedMsg struct {
	deployments []api.Deployment
	err         error
}

// openRollbackViewMsg signals navigation to rollback view.
type openRollbackViewMsg struct {
	appName string
}

// rollbackSelectedMsg is sent when a deployment is selected for rollback.
type rollbackSelectedMsg struct {
	appName      string
	deploymentID string
	version      string
}

// rollbackStartedMsg is sent when a rollback is triggered.
type rollbackStartedMsg struct {
	deployment *api.Deployment
	appName    string
}

// rollbackErrorMsg is sent when rollback fails.
type rollbackErrorMsg struct {
	err     error
	appName string
}

// backFromRollbackMsg signals navigation back from rollback view.
type backFromRollbackMsg struct{}

// NewRollbackModel creates a new rollback model.
func NewRollbackModel(appName string, client api.Client) RollbackModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return RollbackModel{
		appName:     appName,
		deployments: []api.Deployment{},
		cursor:      0,
		loading:     true,
		apiClient:   client,
		spinner:     s,

		// Initialize styles
		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1),
		headerStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("240")).
			BorderBottom(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240")),
		selectedStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("229")).
			Background(lipgloss.Color("57")),
		normalStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")),
		statusSucceeded: lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")),
		statusFailed: lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")),
		statusPending: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")),
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1),
		errorStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true),
		containerStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("205")).
			Padding(1, 2),
	}
}


// Init initializes the rollback model.
func (m RollbackModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.loadDeployments())
}

// loadDeployments fetches deployments from the API.
func (m RollbackModel) loadDeployments() tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return deploymentsLoadedMsg{deployments: []api.Deployment{}, err: nil}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		deployments, err := m.apiClient.ListDeployments(ctx, m.appName)
		return deploymentsLoadedMsg{deployments: deployments, err: err}
	}
}

// Update handles messages for the rollback view.
func (m RollbackModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case deploymentsLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.deployments = msg.deployments
			// Reset cursor if it's out of bounds
			if m.cursor >= len(m.deployments) && len(m.deployments) > 0 {
				m.cursor = len(m.deployments) - 1
			}
		}
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

// handleKeyPress processes keyboard input.
func (m RollbackModel) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "backspace":
		// Navigate back
		return m, func() tea.Msg { return backFromRollbackMsg{} }

	case "j", "down":
		if len(m.deployments) > 0 && m.cursor < len(m.deployments)-1 {
			m.cursor++
		}
		return m, nil

	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
		}
		return m, nil

	case "enter":
		// Select deployment for rollback
		if len(m.deployments) > 0 && m.cursor < len(m.deployments) {
			deployment := m.deployments[m.cursor]
			return m, func() tea.Msg {
				return rollbackSelectedMsg{
					appName:      m.appName,
					deploymentID: deployment.ID,
					version:      deployment.Version,
				}
			}
		}
		return m, nil

	case "r":
		// Refresh the deployment list
		m.loading = true
		m.err = nil
		return m, tea.Batch(m.spinner.Tick, m.loadDeployments())
	}

	return m, nil
}


// View renders the rollback view.
func (m RollbackModel) View() string {
	var b strings.Builder

	// Title
	b.WriteString(m.titleStyle.Render(fmt.Sprintf("🔄 Rollback %s", m.appName)))
	b.WriteString("\n\n")

	// Loading state
	if m.loading {
		b.WriteString(m.spinner.View())
		b.WriteString(" Loading deployments...")
		return b.String()
	}

	// Error state
	if m.err != nil {
		// Check if it's an authentication error
		if cliErr, ok := m.err.(*api.CLIError); ok && cliErr.Code == api.ErrAuthentication {
			b.WriteString(m.errorStyle.Render("Authentication failed"))
			b.WriteString("\n\n")
			b.WriteString(m.helpStyle.Render("Please run 'narvana login' to authenticate"))
			b.WriteString("\n")
			b.WriteString(m.helpStyle.Render("Press 'q' to go back"))
		} else {
			b.WriteString(m.errorStyle.Render("Error: " + m.err.Error()))
			b.WriteString("\n\n")
			b.WriteString(m.helpStyle.Render("Press 'r' to retry, 'q' to go back"))
		}
		return b.String()
	}

	// Empty state
	if len(m.deployments) == 0 {
		b.WriteString("No deployments found.\n\n")
		b.WriteString(m.helpStyle.Render("Press 'r' to refresh, 'q' to go back"))
		return b.String()
	}

	// Header
	header := fmt.Sprintf("%-12s %-12s %-20s", "VERSION", "STATUS", "TIMESTAMP")
	b.WriteString(m.headerStyle.Render(header))
	b.WriteString("\n")

	// Deployment list
	for i, deployment := range m.deployments {
		row := m.renderDeploymentRow(deployment)
		if i == m.cursor {
			b.WriteString(m.selectedStyle.Render(row))
		} else {
			b.WriteString(m.normalStyle.Render(row))
		}
		b.WriteString("\n")
	}

	// Help
	b.WriteString(m.helpStyle.Render("↑/k up • ↓/j down • enter select • r refresh • q back"))

	return b.String()
}

// renderDeploymentRow renders a single deployment row.
func (m RollbackModel) renderDeploymentRow(deployment api.Deployment) string {
	// Format status with color
	statusStr := m.formatStatus(deployment.Status)

	// Format timestamp
	timestamp := deployment.CreatedAt.Format("Jan 2, 15:04")

	// Truncate version if needed
	version := deployment.Version
	if len(version) > 12 {
		version = version[:9] + "..."
	}

	return fmt.Sprintf("%-12s %-12s %-20s",
		version,
		statusStr,
		timestamp,
	)
}

// formatStatus returns a styled status string.
func (m RollbackModel) formatStatus(status api.DeploymentStatus) string {
	switch status {
	case api.DeployStatusSucceeded:
		return m.statusSucceeded.Render(string(status))
	case api.DeployStatusFailed:
		return m.statusFailed.Render(string(status))
	case api.DeployStatusPending, api.DeployStatusBuilding, api.DeployStatusDeploying:
		return m.statusPending.Render(string(status))
	default:
		return string(status)
	}
}

// GetAppName returns the app name (for testing).
func (m RollbackModel) GetAppName() string {
	return m.appName
}

// GetDeployments returns the current list of deployments (for testing).
func (m RollbackModel) GetDeployments() []api.Deployment {
	return m.deployments
}

// GetCursor returns the current cursor position (for testing).
func (m RollbackModel) GetCursor() int {
	return m.cursor
}

// SetDeployments sets the deployments list (for testing).
func (m *RollbackModel) SetDeployments(deployments []api.Deployment) {
	m.deployments = deployments
	m.loading = false
}

// SetCursor sets the cursor position (for testing).
func (m *RollbackModel) SetCursor(cursor int) {
	m.cursor = cursor
}

// IsLoading returns the loading state (for testing).
func (m RollbackModel) IsLoading() bool {
	return m.loading
}
