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

// AppDetailModel represents the application detail view.
type AppDetailModel struct {
	app       *api.App
	services  []api.Service
	cursor    int
	loading   bool
	err       error
	width     int
	height    int
	apiClient api.Client
	spinner   spinner.Model

	// Styles
	titleStyle      lipgloss.Style
	labelStyle      lipgloss.Style
	valueStyle      lipgloss.Style
	headerStyle     lipgloss.Style
	selectedStyle   lipgloss.Style
	normalStyle     lipgloss.Style
	statusRunning   lipgloss.Style
	statusStarting  lipgloss.Style
	statusStopped   lipgloss.Style
	statusFailed    lipgloss.Style
	helpStyle       lipgloss.Style
	errorStyle      lipgloss.Style
	sectionStyle    lipgloss.Style
}

// servicesLoadedMsg is sent when services are loaded from the API.
type servicesLoadedMsg struct {
	services []api.Service
	err      error
}

// backToDashboardMsg signals navigation back to the dashboard.
type backToDashboardMsg struct{}

// openScaleServiceFormMsg signals to open the scale service form.
type openScaleServiceFormMsg struct {
	appName     string
	serviceName string
	replicas    int
}

// openRestartServiceDialogMsg signals to open the restart service confirmation dialog.
type openRestartServiceDialogMsg struct {
	appName     string
	serviceName string
}

// openAddServiceFormMsg signals to open the add service form.
type openAddServiceFormMsg struct {
	appName string
}

// openEditServiceFormMsg signals to open the edit service form.
// Implements Requirement 6.1 - Provide option to edit build strategy.
// Implements Requirement 14.2 - Handle E key for edit.
type openEditServiceFormMsg struct {
	appName     string
	serviceName string
	service     *api.Service
}

// openDeployServiceDialogMsg signals to open the deploy service dialog.
type openDeployServiceDialogMsg struct {
	appName     string
	serviceName string
}

// NewAppDetail creates a new app detail model.
func NewAppDetail(app *api.App, client api.Client) AppDetailModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return AppDetailModel{
		app:       app,
		services:  []api.Service{},
		cursor:    0,
		loading:   true,
		apiClient: client,
		spinner:   s,

		// Initialize styles
		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1),
		labelStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Width(14),
		valueStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")),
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
		statusStarting: lipgloss.NewStyle().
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
		sectionStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginTop(1).
			MarginBottom(1),
	}
}


// Init initializes the app detail model.
func (m AppDetailModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.loadServices())
}

// loadServices fetches services from the API.
func (m AppDetailModel) loadServices() tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil || m.app == nil {
			return servicesLoadedMsg{services: []api.Service{}, err: nil}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		services, err := m.apiClient.ListServices(ctx, m.app.Name)
		return servicesLoadedMsg{services: services, err: err}
	}
}

// Update handles messages for the app detail view.
func (m AppDetailModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case servicesLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.services = msg.services
			// Reset cursor if it's out of bounds
			if m.cursor >= len(m.services) && len(m.services) > 0 {
				m.cursor = len(m.services) - 1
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
func (m AppDetailModel) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "esc", "backspace":
		// Navigate back to dashboard
		return m, func() tea.Msg { return backToDashboardMsg{} }

	case "j", "down":
		if len(m.services) > 0 && m.cursor < len(m.services)-1 {
			m.cursor++
		}
		return m, nil

	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
		}
		return m, nil

	case "a":
		// Add service - open add service form
		if m.app != nil {
			return m, func() tea.Msg {
				return openAddServiceFormMsg{appName: m.app.Name}
			}
		}
		return m, nil

	case "E":
		// Edit service - open edit service form (uppercase E)
		// Implements Requirement 6.1 - Provide option to edit build strategy.
		// Implements Requirement 14.2 - Handle E key for edit.
		if len(m.services) > 0 && m.cursor < len(m.services) && m.app != nil {
			svc := m.services[m.cursor]
			return m, func() tea.Msg {
				return openEditServiceFormMsg{
					appName:     m.app.Name,
					serviceName: svc.Name,
					service:     &svc,
				}
			}
		}
		return m, nil

	case "d":
		// Deploy service - open deploy service dialog
		if len(m.services) > 0 && m.cursor < len(m.services) && m.app != nil {
			svc := m.services[m.cursor]
			return m, func() tea.Msg {
				return openDeployServiceDialogMsg{
					appName:     m.app.Name,
					serviceName: svc.Name,
				}
			}
		}
		return m, nil

	case "r":
		// Open rollback view
		if m.app != nil {
			return m, func() tea.Msg { return openRollbackViewMsg{appName: m.app.Name} }
		}
		return m, nil

	case "R":
		// Restart service (shift+r) - open confirmation dialog
		if len(m.services) > 0 && m.cursor < len(m.services) && m.app != nil {
			svc := m.services[m.cursor]
			return m, func() tea.Msg {
				return openRestartServiceDialogMsg{
					appName:     m.app.Name,
					serviceName: svc.Name,
				}
			}
		}
		return m, nil

	case "s":
		// Scale service - open scale form
		if len(m.services) > 0 && m.cursor < len(m.services) && m.app != nil {
			svc := m.services[m.cursor]
			return m, func() tea.Msg {
				return openScaleServiceFormMsg{
					appName:     m.app.Name,
					serviceName: svc.Name,
					replicas:    svc.Replicas,
				}
			}
		}
		return m, nil

	case "e":
		// Open secrets view
		if m.app != nil {
			return m, func() tea.Msg { return openSecretsViewMsg{appName: m.app.Name} }
		}
		return m, nil

	case "x":
		// Restart service (legacy key, kept for compatibility)
		if len(m.services) > 0 && m.cursor < len(m.services) {
			return m, m.restartService(m.services[m.cursor].Name)
		}
		return m, nil
	}

	return m, nil
}

// restartService sends a restart command for the selected service.
func (m AppDetailModel) restartService(serviceName string) tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil || m.app == nil {
			return nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		_ = m.apiClient.RestartService(ctx, m.app.Name, serviceName)
		// Reload services after restart
		services, err := m.apiClient.ListServices(ctx, m.app.Name)
		return servicesLoadedMsg{services: services, err: err}
	}
}


// View renders the app detail view.
func (m AppDetailModel) View() string {
	var b strings.Builder

	if m.app == nil {
		b.WriteString(m.errorStyle.Render("No application selected"))
		return b.String()
	}

	// Title
	b.WriteString(m.titleStyle.Render(fmt.Sprintf("📦 %s", m.app.Name)))
	b.WriteString("\n\n")

	// App info section
	b.WriteString(m.renderAppInfo())
	b.WriteString("\n")

	// Services section
	b.WriteString(m.sectionStyle.Render("Services"))
	b.WriteString("\n")

	// Loading state
	if m.loading {
		b.WriteString(m.spinner.View())
		b.WriteString(" Loading services...")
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
			b.WriteString(m.helpStyle.Render("Press 'esc' to go back"))
		} else {
			b.WriteString(m.errorStyle.Render("Error: " + m.err.Error()))
			b.WriteString("\n\n")
			b.WriteString(m.helpStyle.Render("Press 'r' to retry, 'esc' to go back"))
		}
		return b.String()
	}

	// Empty services state
	if len(m.services) == 0 {
		b.WriteString("No services found.\n\n")
		b.WriteString(m.helpStyle.Render("Press 'a' to add service, 'r' to refresh, 'esc' to go back"))
		return b.String()
	}

	// Calculate column widths based on terminal width
	nameWidth, statusWidth, replicaWidth, sourceWidth, strategyWidth, configWidth := m.calculateColumnWidths()

	// Services header - updated to show source type and build strategy
	header := fmt.Sprintf("%-*s %-*s %-*s %-*s %-*s %-*s", nameWidth, "NAME", statusWidth, "STATUS", replicaWidth, "REPLICAS", sourceWidth, "SOURCE", strategyWidth, "STRATEGY", configWidth, "CONFIGURATION")
	b.WriteString(m.headerStyle.Render(header))
	b.WriteString("\n")

	// Services list
	for i, svc := range m.services {
		row := m.renderServiceRowWithWidths(svc, nameWidth, statusWidth, replicaWidth, sourceWidth, strategyWidth, configWidth)
		if i == m.cursor {
			b.WriteString(m.selectedStyle.Render(row))
		} else {
			b.WriteString(m.normalStyle.Render(row))
		}
		b.WriteString("\n")
	}

	// Help - updated with new actions
	b.WriteString(m.helpStyle.Render("↑/k up • ↓/j down • a add • E edit • d deploy • s scale • R restart • e secrets • r rollback • esc back"))

	return b.String()
}

// calculateColumnWidths calculates responsive column widths based on terminal width.
func (m AppDetailModel) calculateColumnWidths() (nameWidth, statusWidth, replicaWidth, sourceWidth, strategyWidth, configWidth int) {
	// Default widths for narrow terminals
	if m.width < 80 {
		return 12, 8, 6, 6, 10, 15
	}
	if m.width < 100 {
		return 15, 10, 8, 6, 12, 20
	}
	if m.width < 120 {
		return 16, 10, 8, 8, 14, 25
	}
	// Wide terminal
	return 18, 10, 8, 8, 14, 30
}

// renderServiceRowWithWidths renders a single service row with specified column widths.
func (m AppDetailModel) renderServiceRowWithWidths(svc api.Service, nameWidth, statusWidth, replicaWidth, sourceWidth, strategyWidth, configWidth int) string {
	statusStr := m.formatServiceStatus(svc.Status)
	replicas := fmt.Sprintf("%d/%d", svc.ReadyReplicas, svc.Replicas)
	sourceType := m.formatSourceType(svc.SourceType)
	strategyStr := m.formatBuildStrategy(svc.BuildStrategy)
	sourceConfig := m.formatSourceConfig(svc)

	return fmt.Sprintf("%-*s %-*s %-*s %-*s %-*s %-*s",
		nameWidth, truncateString(svc.Name, nameWidth),
		statusWidth, statusStr,
		replicaWidth, replicas,
		sourceWidth, sourceType,
		strategyWidth, truncateString(strategyStr, strategyWidth),
		configWidth, truncateString(sourceConfig, configWidth),
	)
}

// renderAppInfo renders the application information section.
func (m AppDetailModel) renderAppInfo() string {
	var b strings.Builder

	// Status
	statusStr := m.formatAppStatus(m.app.Status)
	b.WriteString(m.labelStyle.Render("Status:"))
	b.WriteString(statusStr)
	b.WriteString("\n")

	// Service Count
	b.WriteString(m.labelStyle.Render("Services:"))
	b.WriteString(m.valueStyle.Render(fmt.Sprintf("%d", m.app.ServiceCount)))
	b.WriteString("\n")

	// Created At
	b.WriteString(m.labelStyle.Render("Created:"))
	b.WriteString(m.valueStyle.Render(m.app.CreatedAt.Format("Jan 2, 2006 15:04")))
	b.WriteString("\n")

	// Last Deploy
	b.WriteString(m.labelStyle.Render("Last Deploy:"))
	if m.app.LastDeployAt != nil {
		b.WriteString(m.valueStyle.Render(formatRelativeTime(*m.app.LastDeployAt)))
	} else {
		b.WriteString(m.valueStyle.Render("Never"))
	}
	b.WriteString("\n")

	return b.String()
}

// renderServiceRow renders a single service row.
func (m AppDetailModel) renderServiceRow(svc api.Service) string {
	statusStr := m.formatServiceStatus(svc.Status)
	replicas := fmt.Sprintf("%d/%d", svc.ReadyReplicas, svc.Replicas)
	sourceType := m.formatSourceType(svc.SourceType)
	strategyStr := m.formatBuildStrategy(svc.BuildStrategy)
	sourceConfig := m.formatSourceConfig(svc)

	return fmt.Sprintf("%-18s %-10s %-8s %-8s %-14s %-30s",
		truncateString(svc.Name, 18),
		statusStr,
		replicas,
		sourceType,
		strategyStr,
		truncateString(sourceConfig, 30),
	)
}

// formatSourceType returns a formatted source type string.
func (m AppDetailModel) formatSourceType(sourceType api.SourceType) string {
	switch sourceType {
	case api.SourceTypeGit:
		return "git"
	case api.SourceTypeFlake:
		return "flake"
	case api.SourceTypeImage:
		return "image"
	default:
		return "-"
	}
}

// formatSourceConfig returns a formatted source configuration string.
func (m AppDetailModel) formatSourceConfig(svc api.Service) string {
	switch svc.SourceType {
	case api.SourceTypeGit:
		if svc.GitRepo != "" {
			config := svc.GitRepo
			if svc.GitRef != "" && svc.GitRef != "main" {
				config += "@" + svc.GitRef
			}
			return config
		}
		return "-"
	case api.SourceTypeFlake:
		if svc.FlakeURI != "" {
			return svc.FlakeURI
		}
		return "-"
	case api.SourceTypeImage:
		if svc.Image != "" {
			return svc.Image
		}
		return "-"
	default:
		return "-"
	}
}

// formatBuildStrategy returns a formatted build strategy string.
// Implements Requirement 4.1 - Display the build strategy for the service.
// Implements Requirement 4.3 - Indicate when service has generated flake.
func (m AppDetailModel) formatBuildStrategy(strategy api.BuildStrategy) string {
	if strategy == "" {
		return "-"
	}
	
	// Add indicator for strategies that generate flakes
	strategyStr := string(strategy)
	if HasGeneratedFlake(strategy) {
		strategyStr += " ✨"
	}
	return strategyStr
}

// HasGeneratedFlake returns true if the build strategy generates a flake.
// Auto-* strategies generate flakes automatically.
// Implements Requirement 4.3 - Indicate when service has generated flake.
func HasGeneratedFlake(strategy api.BuildStrategy) bool {
	switch strategy {
	case api.BuildStrategyAutoGo,
		api.BuildStrategyAutoRust,
		api.BuildStrategyAutoNode,
		api.BuildStrategyAutoPython,
		api.BuildStrategyAuto:
		return true
	default:
		return false
	}
}

// formatBuildConfig returns a formatted build configuration string.
// Implements Requirement 4.2 - Display relevant build configuration options.
func (m AppDetailModel) formatBuildConfig(svc api.Service) string {
	if svc.BuildConfig == nil {
		return ""
	}

	var parts []string

	// Add strategy-specific config info
	switch svc.BuildStrategy {
	case api.BuildStrategyAutoGo:
		if svc.BuildConfig.GoVersion != "" {
			parts = append(parts, "go:"+svc.BuildConfig.GoVersion)
		}
		if svc.BuildConfig.CGOEnabled {
			parts = append(parts, "cgo")
		}
	case api.BuildStrategyAutoNode:
		if svc.BuildConfig.NodeVersion != "" {
			parts = append(parts, "node:"+svc.BuildConfig.NodeVersion)
		}
		if svc.BuildConfig.PackageManager != "" {
			parts = append(parts, svc.BuildConfig.PackageManager)
		}
	case api.BuildStrategyAutoRust:
		if svc.BuildConfig.RustEdition != "" {
			parts = append(parts, "rust:"+svc.BuildConfig.RustEdition)
		}
	case api.BuildStrategyAutoPython:
		if svc.BuildConfig.PythonVersion != "" {
			parts = append(parts, "py:"+svc.BuildConfig.PythonVersion)
		}
	}

	// Add entry point if set
	if svc.BuildConfig.EntryPoint != "" {
		parts = append(parts, "entry:"+svc.BuildConfig.EntryPoint)
	}

	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ", ")
}

// formatAppStatus returns a styled app status string.
func (m AppDetailModel) formatAppStatus(status api.AppStatus) string {
	switch status {
	case api.AppStatusRunning:
		return m.statusRunning.Render(string(status))
	case api.AppStatusDeploying:
		return m.statusStarting.Render(string(status))
	case api.AppStatusStopped:
		return m.statusStopped.Render(string(status))
	case api.AppStatusFailed:
		return m.statusFailed.Render(string(status))
	default:
		return string(status)
	}
}

// formatServiceStatus returns a styled service status string.
func (m AppDetailModel) formatServiceStatus(status api.ServiceStatus) string {
	switch status {
	case api.ServiceStatusRunning:
		return m.statusRunning.Render(string(status))
	case api.ServiceStatusStarting:
		return m.statusStarting.Render(string(status))
	case api.ServiceStatusStopped:
		return m.statusStopped.Render(string(status))
	case api.ServiceStatusFailed:
		return m.statusFailed.Render(string(status))
	default:
		return string(status)
	}
}

// GetApp returns the current app (for testing).
func (m AppDetailModel) GetApp() *api.App {
	return m.app
}

// GetServices returns the current list of services (for testing).
func (m AppDetailModel) GetServices() []api.Service {
	return m.services
}

// GetCursor returns the current cursor position (for testing).
func (m AppDetailModel) GetCursor() int {
	return m.cursor
}

// SetServices sets the services list (for testing).
func (m *AppDetailModel) SetServices(services []api.Service) {
	m.services = services
	m.loading = false
}

// SetCursor sets the cursor position (for testing).
func (m *AppDetailModel) SetCursor(cursor int) {
	m.cursor = cursor
}
