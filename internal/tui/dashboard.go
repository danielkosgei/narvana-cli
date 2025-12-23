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

// ViewState represents the current view in the TUI.
type ViewState int

const (
	ViewDashboard ViewState = iota
	ViewAppDetail
	ViewLogs
	ViewSecrets
	ViewRollback
)

// OverlayState represents the current overlay in the TUI.
type OverlayState int

const (
	OverlayNone OverlayState = iota
	OverlayCreateApp
	OverlayDeleteApp
	OverlayDeploy
	OverlayScale
	OverlayRestartConfirm
	OverlayAddSecret
	OverlayDeleteSecret
	OverlayHelp
	OverlayRollbackConfirm
	OverlayLoading
	OverlayAddService
	OverlayDeployService
	OverlayEnhancedAddService
	OverlayEditService
)

// DashboardModel represents the main TUI dashboard.
type DashboardModel struct {
	apps      []api.App
	cursor    int
	loading   bool
	err       error
	width     int
	height    int
	apiClient api.Client
	spinner   spinner.Model
	viewState ViewState

	// Styles
	titleStyle       lipgloss.Style
	headerStyle      lipgloss.Style
	selectedStyle    lipgloss.Style
	normalStyle      lipgloss.Style
	statusRunning    lipgloss.Style
	statusDeploying  lipgloss.Style
	statusStopped    lipgloss.Style
	statusFailed     lipgloss.Style
	helpStyle        lipgloss.Style
	errorStyle       lipgloss.Style
}

// appsLoadedMsg is sent when apps are loaded from the API.
type appsLoadedMsg struct {
	apps []api.App
	err  error
}

// NewDashboard creates a new dashboard model.
func NewDashboard(client api.Client) DashboardModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return DashboardModel{
		apps:      []api.App{},
		cursor:    0,
		loading:   true,
		apiClient: client,
		spinner:   s,
		viewState: ViewDashboard,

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
		statusRunning: lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")),
		statusDeploying: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")),
		statusStopped: lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")),
		statusFailed: lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")),
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1),
		errorStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true),
	}
}


// Init initializes the dashboard model.
func (m DashboardModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.loadApps())
}

// loadApps fetches applications from the API.
func (m DashboardModel) loadApps() tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return appsLoadedMsg{apps: []api.App{}, err: nil}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		apps, err := m.apiClient.ListApps(ctx)
		return appsLoadedMsg{apps: apps, err: err}
	}
}

// Update handles messages for the dashboard.
func (m DashboardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case appsLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.apps = msg.apps
			// Reset cursor if it's out of bounds
			if m.cursor >= len(m.apps) && len(m.apps) > 0 {
				m.cursor = len(m.apps) - 1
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

// openAppDetailMsg signals navigation to app detail view.
type openAppDetailMsg struct {
	app *api.App
}

// openLogViewerMsg signals navigation to log viewer.
type openLogViewerMsg struct {
	appName string
}

// openCreateAppFormMsg signals to open the create app form.
type openCreateAppFormMsg struct{}

// openDeleteAppDialogMsg signals to open the delete app confirmation dialog.
type openDeleteAppDialogMsg struct {
	appName string
}

// openDeployFormMsg signals to open the deploy form.
type openDeployFormMsg struct {
	appName string
}

// handleKeyPress processes keyboard input.
func (m DashboardModel) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "j", "down":
		if len(m.apps) > 0 && m.cursor < len(m.apps)-1 {
			m.cursor++
		}
		return m, nil

	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
		}
		return m, nil

	case "enter":
		// Navigate to app detail view
		if len(m.apps) > 0 && m.cursor < len(m.apps) {
			app := m.apps[m.cursor]
			return m, func() tea.Msg { return openAppDetailMsg{app: &app} }
		}
		return m, nil

	case "c":
		// Open create app form
		return m, func() tea.Msg { return openCreateAppFormMsg{} }

	case "d":
		// Initiate deployment
		if len(m.apps) > 0 && m.cursor < len(m.apps) {
			appName := m.apps[m.cursor].Name
			return m, func() tea.Msg { return openDeployFormMsg{appName: appName} }
		}
		return m, nil

	case "x":
		// Open delete app confirmation dialog
		if len(m.apps) > 0 && m.cursor < len(m.apps) {
			appName := m.apps[m.cursor].Name
			return m, func() tea.Msg { return openDeleteAppDialogMsg{appName: appName} }
		}
		return m, nil

	case "l":
		// Open log viewer
		if len(m.apps) > 0 && m.cursor < len(m.apps) {
			appName := m.apps[m.cursor].Name
			return m, func() tea.Msg { return openLogViewerMsg{appName: appName} }
		}
		return m, nil

	case "r":
		// Refresh the app list
		m.loading = true
		m.err = nil
		return m, tea.Batch(m.spinner.Tick, m.loadApps())
	}

	return m, nil
}


// View renders the dashboard.
func (m DashboardModel) View() string {
	var b strings.Builder

	// Title
	b.WriteString(m.titleStyle.Render("🚀 Narvana Dashboard"))
	b.WriteString("\n\n")

	// Loading state
	if m.loading {
		b.WriteString(m.spinner.View())
		b.WriteString(" Loading applications...")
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
			b.WriteString(m.helpStyle.Render("Press 'q' to quit"))
		} else {
			b.WriteString(m.errorStyle.Render("Error: " + m.err.Error()))
			b.WriteString("\n\n")
			b.WriteString(m.helpStyle.Render("Press 'r' to retry, 'q' to quit"))
		}
		return b.String()
	}

	// Empty state
	if len(m.apps) == 0 {
		b.WriteString("No applications found.\n\n")
		b.WriteString(m.helpStyle.Render("Press 'c' to create app, 'r' to refresh, 'q' to quit"))
		return b.String()
	}

	// Calculate column widths based on terminal width
	nameWidth, statusWidth, svcWidth, deployWidth := m.calculateColumnWidths()

	// Header
	header := fmt.Sprintf("%-*s %-*s %-*s %-*s", nameWidth, "NAME", statusWidth, "STATUS", svcWidth, "SERVICES", deployWidth, "LAST DEPLOY")
	b.WriteString(m.headerStyle.Render(header))
	b.WriteString("\n")

	// App list
	for i, app := range m.apps {
		row := m.renderAppRowWithWidths(app, nameWidth, statusWidth, svcWidth, deployWidth)
		if i == m.cursor {
			b.WriteString(m.selectedStyle.Render(row))
		} else {
			b.WriteString(m.normalStyle.Render(row))
		}
		b.WriteString("\n")
	}

	// Help
	b.WriteString(m.helpStyle.Render("↑/k up • ↓/j down • enter details • c create • d deploy • l logs • r refresh • q quit"))

	return b.String()
}

// MinColumnWidth is the minimum width for any column in the dashboard.
const MinColumnWidth = 10

// calculateColumnWidths calculates responsive column widths based on terminal width.
// Returns nameWidth, statusWidth, svcWidth, deployWidth.
// Each column has a minimum width of MinColumnWidth (10 characters).
// The total width of all columns will not exceed the terminal width.
func (m DashboardModel) calculateColumnWidths() (nameWidth, statusWidth, svcWidth, deployWidth int) {
	return CalculateColumnWidths(m.width)
}

// CalculateColumnWidths calculates responsive column widths based on terminal width.
// This function is exported for testing purposes.
// Returns nameWidth, statusWidth, svcWidth, deployWidth.
// Each column has a minimum width of MinColumnWidth (10 characters).
// The total width of all columns will not exceed the terminal width.
func CalculateColumnWidths(terminalWidth int) (nameWidth, statusWidth, svcWidth, deployWidth int) {
	// Minimum widths for each column
	minName := MinColumnWidth
	minStatus := MinColumnWidth
	minSvc := MinColumnWidth
	minDeploy := MinColumnWidth

	// Total minimum width needed
	totalMinWidth := minName + minStatus + minSvc + minDeploy

	// If terminal is too narrow, use minimum widths
	if terminalWidth <= totalMinWidth {
		return minName, minStatus, minSvc, minDeploy
	}

	// Calculate available extra space
	extraSpace := terminalWidth - totalMinWidth

	// Distribute extra space proportionally
	// Name column gets 40% of extra space
	// Status column gets 20% of extra space
	// Services column gets 15% of extra space
	// Deploy column gets 25% of extra space
	nameExtra := extraSpace * 40 / 100
	statusExtra := extraSpace * 20 / 100
	svcExtra := extraSpace * 15 / 100
	deployExtra := extraSpace - nameExtra - statusExtra - svcExtra // Remainder to avoid rounding issues

	nameWidth = minName + nameExtra
	statusWidth = minStatus + statusExtra
	svcWidth = minSvc + svcExtra
	deployWidth = minDeploy + deployExtra

	return nameWidth, statusWidth, svcWidth, deployWidth
}

// renderAppRowWithWidths renders a single application row with specified column widths.
func (m DashboardModel) renderAppRowWithWidths(app api.App, nameWidth, statusWidth, svcWidth, deployWidth int) string {
	// Format status with color
	statusStr := m.formatStatus(app.Status)

	// Format last deploy time
	lastDeploy := "Never"
	if app.LastDeployAt != nil {
		lastDeploy = formatRelativeTime(*app.LastDeployAt)
	}

	return fmt.Sprintf("%-*s %-*s %-*d %-*s",
		nameWidth, TruncateName(app.Name, nameWidth),
		statusWidth, statusStr,
		svcWidth, app.ServiceCount,
		deployWidth, lastDeploy,
	)
}

// renderAppRow renders a single application row.
func (m DashboardModel) renderAppRow(app api.App) string {
	// Format status with color
	statusStr := m.formatStatus(app.Status)

	// Format last deploy time
	lastDeploy := "Never"
	if app.LastDeployAt != nil {
		lastDeploy = formatRelativeTime(*app.LastDeployAt)
	}

	return fmt.Sprintf("%-20s %-12s %-10d %-20s",
		TruncateName(app.Name, 20),
		statusStr,
		app.ServiceCount,
		lastDeploy,
	)
}

// formatStatus returns a styled status string.
func (m DashboardModel) formatStatus(status api.AppStatus) string {
	switch status {
	case api.AppStatusRunning:
		return m.statusRunning.Render(string(status))
	case api.AppStatusDeploying:
		return m.statusDeploying.Render(string(status))
	case api.AppStatusStopped:
		return m.statusStopped.Render(string(status))
	case api.AppStatusFailed:
		return m.statusFailed.Render(string(status))
	default:
		return string(status)
	}
}

// formatRelativeTime formats a time as a relative string.
func formatRelativeTime(t time.Time) string {
	now := time.Now()
	diff := now.Sub(t)

	switch {
	case diff < time.Minute:
		return "just now"
	case diff < time.Hour:
		mins := int(diff.Minutes())
		if mins == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", mins)
	case diff < 24*time.Hour:
		hours := int(diff.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	case diff < 7*24*time.Hour:
		days := int(diff.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	default:
		return t.Format("Jan 2, 2006")
	}
}

// truncateString truncates a string to the specified length.
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// TruncateName truncates a name to fit within the specified column width.
// If the name exceeds the width, it is truncated to (width - 3) characters
// followed by "...". Handles edge cases for very short widths.
// This function is exported for testing purposes.
func TruncateName(name string, width int) string {
	// Handle edge cases for very short widths
	if width <= 0 {
		return ""
	}
	if width <= 3 {
		// For very short widths, just truncate without ellipsis
		if len(name) <= width {
			return name
		}
		return name[:width]
	}
	// Normal case: if name fits, return as-is
	if len(name) <= width {
		return name
	}
	// Truncate and append ellipsis
	return name[:width-3] + "..."
}

// GetApps returns the current list of apps (for testing).
func (m DashboardModel) GetApps() []api.App {
	return m.apps
}

// GetCursor returns the current cursor position (for testing).
func (m DashboardModel) GetCursor() int {
	return m.cursor
}

// SetApps sets the apps list (for testing).
func (m *DashboardModel) SetApps(apps []api.App) {
	m.apps = apps
	m.loading = false
}

// SetCursor sets the cursor position (for testing).
func (m *DashboardModel) SetCursor(cursor int) {
	m.cursor = cursor
}
