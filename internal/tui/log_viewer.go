// Package tui provides the interactive terminal user interface.
package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/narvanalabs/narvana-cli/internal/api"
	"github.com/narvanalabs/narvana-cli/internal/output"
)

// LogViewerModel represents the log viewer view.
type LogViewerModel struct {
	appName     string
	logs        []api.LogEntry
	viewport    viewport.Model
	searchInput textinput.Model
	searchTerm  string
	filter      string // service filter
	loading     bool
	err         error
	width       int
	height      int
	apiClient   api.Client
	spinner     spinner.Model
	searching   bool // whether search input is active

	// Styles
	titleStyle    lipgloss.Style
	helpStyle     lipgloss.Style
	errorStyle    lipgloss.Style
	searchStyle   lipgloss.Style
	filterStyle   lipgloss.Style
	infoStyle     lipgloss.Style
}

// logsLoadedMsg is sent when logs are loaded from the API.
type logsLoadedMsg struct {
	logs []api.LogEntry
	err  error
}

// backFromLogsMsg signals navigation back from logs view.
type backFromLogsMsg struct{}

// NewLogViewer creates a new log viewer model.
func NewLogViewerModel(appName string, client api.Client) LogViewerModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	ti := textinput.New()
	ti.Placeholder = "Search logs..."
	ti.CharLimit = 100
	ti.Width = 40

	vp := viewport.New(80, 20)
	vp.SetContent("")

	return LogViewerModel{
		appName:     appName,
		logs:        []api.LogEntry{},
		viewport:    vp,
		searchInput: ti,
		searchTerm:  "",
		filter:      "",
		loading:     true,
		apiClient:   client,
		spinner:     s,
		searching:   false,

		// Initialize styles
		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1),
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1),
		errorStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true),
		searchStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")),
		filterStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("39")),
		infoStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")),
	}
}


// Init initializes the log viewer model.
func (m LogViewerModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.loadLogs())
}

// loadLogs fetches logs from the API.
func (m LogViewerModel) loadLogs() tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return logsLoadedMsg{logs: []api.LogEntry{}, err: nil}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		opts := api.LogOptions{
			Service: m.filter,
			Tail:    100, // Default to last 100 entries
		}
		logs, err := m.apiClient.GetLogs(ctx, m.appName, opts)
		return logsLoadedMsg{logs: logs, err: err}
	}
}

// Update handles messages for the log viewer.
func (m LogViewerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.searching {
			return m.handleSearchInput(msg)
		}
		return m.handleKeyPress(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// Reserve space for title, info bar, and help
		headerHeight := 4
		footerHeight := 2
		viewportWidth := msg.Width
		viewportHeight := msg.Height - headerHeight - footerHeight
		if viewportHeight < 1 {
			viewportHeight = 1
		}
		if viewportWidth < 1 {
			viewportWidth = 80
		}
		m.viewport.Width = viewportWidth
		m.viewport.Height = viewportHeight
		m.updateViewportContent()
		return m, nil

	case logsLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.logs = msg.logs
			m.updateViewportContent()
		}
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)
	}

	// Update viewport
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

// handleKeyPress processes keyboard input when not searching.
func (m LogViewerModel) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "esc", "backspace":
		// Navigate back
		return m, func() tea.Msg { return backFromLogsMsg{} }

	case "/":
		// Enter search mode
		m.searching = true
		m.searchInput.Focus()
		return m, textinput.Blink

	case "f":
		// Cycle through service filters (simplified - would need service list)
		// For now, clear filter
		m.filter = ""
		m.loading = true
		return m, tea.Batch(m.spinner.Tick, m.loadLogs())

	case "r":
		// Refresh logs
		m.loading = true
		m.err = nil
		return m, tea.Batch(m.spinner.Tick, m.loadLogs())

	case "g":
		// Go to top
		m.viewport.GotoTop()
		return m, nil

	case "G":
		// Go to bottom
		m.viewport.GotoBottom()
		return m, nil

	case "j", "down":
		m.viewport.LineDown(1)
		return m, nil

	case "k", "up":
		m.viewport.LineUp(1)
		return m, nil

	case "ctrl+d":
		m.viewport.HalfViewDown()
		return m, nil

	case "ctrl+u":
		m.viewport.HalfViewUp()
		return m, nil
	}

	return m, nil
}

// handleSearchInput processes keyboard input during search.
func (m LogViewerModel) handleSearchInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		// Apply search
		m.searchTerm = m.searchInput.Value()
		m.searching = false
		m.searchInput.Blur()
		m.updateViewportContent()
		return m, nil

	case "esc":
		// Cancel search
		m.searching = false
		m.searchInput.Blur()
		m.searchInput.SetValue(m.searchTerm) // Restore previous search
		return m, nil
	}

	// Update text input
	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)
	return m, cmd
}


// updateViewportContent updates the viewport with filtered and formatted logs.
func (m *LogViewerModel) updateViewportContent() {
	var content strings.Builder

	// Filter logs by service if filter is set
	filteredLogs := output.FilterLogsByService(m.logs, m.filter)

	// Apply search filter if search term is set
	if m.searchTerm != "" {
		searchFiltered := make([]api.LogEntry, 0)
		searchLower := strings.ToLower(m.searchTerm)
		for _, entry := range filteredLogs {
			if strings.Contains(strings.ToLower(entry.Message), searchLower) ||
				strings.Contains(strings.ToLower(entry.Service), searchLower) {
				searchFiltered = append(searchFiltered, entry)
			}
		}
		filteredLogs = searchFiltered
	}

	// Format each log entry with color coding
	for _, entry := range filteredLogs {
		content.WriteString(output.FormatLogEntryWithColor(entry))
		content.WriteString("\n")
	}

	m.viewport.SetContent(content.String())
}

// View renders the log viewer.
func (m LogViewerModel) View() string {
	var b strings.Builder

	// Title
	b.WriteString(m.titleStyle.Render(fmt.Sprintf("📋 Logs: %s", m.appName)))
	b.WriteString("\n")

	// Info bar (filter and search status)
	b.WriteString(m.renderInfoBar())
	b.WriteString("\n")

	// Loading state
	if m.loading {
		b.WriteString(m.spinner.View())
		b.WriteString(" Loading logs...")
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

	// Search input (if active)
	if m.searching {
		b.WriteString(m.searchStyle.Render("Search: "))
		b.WriteString(m.searchInput.View())
		b.WriteString("\n")
	}

	// Viewport with logs
	b.WriteString(m.viewport.View())
	b.WriteString("\n")

	// Help
	if m.searching {
		b.WriteString(m.helpStyle.Render("enter apply • esc cancel"))
	} else {
		b.WriteString(m.helpStyle.Render("↑/k up • ↓/j down • g top • G bottom • / search • f filter • r refresh • esc back • q quit"))
	}

	return b.String()
}

// renderInfoBar renders the info bar showing filter and search status.
func (m LogViewerModel) renderInfoBar() string {
	var parts []string

	// Log count
	parts = append(parts, m.infoStyle.Render(fmt.Sprintf("%d entries", len(m.logs))))

	// Filter status
	if m.filter != "" {
		parts = append(parts, m.filterStyle.Render(fmt.Sprintf("filter: %s", m.filter)))
	}

	// Search status
	if m.searchTerm != "" {
		parts = append(parts, m.searchStyle.Render(fmt.Sprintf("search: %s", m.searchTerm)))
	}

	return strings.Join(parts, " • ")
}

// SetFilter sets the service filter.
func (m *LogViewerModel) SetFilter(filter string) {
	m.filter = filter
}

// GetLogs returns the current logs (for testing).
func (m LogViewerModel) GetLogs() []api.LogEntry {
	return m.logs
}

// GetSearchTerm returns the current search term (for testing).
func (m LogViewerModel) GetSearchTerm() string {
	return m.searchTerm
}

// GetFilter returns the current filter (for testing).
func (m LogViewerModel) GetFilter() string {
	return m.filter
}

// SetLogs sets the logs (for testing).
func (m *LogViewerModel) SetLogs(logs []api.LogEntry) {
	m.logs = logs
	m.loading = false
	m.updateViewportContent()
}

// SetSearchTerm sets the search term (for testing).
func (m *LogViewerModel) SetSearchTerm(term string) {
	m.searchTerm = term
	m.searchInput.SetValue(term)
	m.updateViewportContent()
}

// IsSearching returns whether search mode is active (for testing).
func (m LogViewerModel) IsSearching() bool {
	return m.searching
}


// SetApp sets the app name for the log viewer.
func (m *LogViewerModel) SetApp(appName string) {
	m.appName = appName
}

// SetDeploymentID sets a deployment ID filter for the log viewer.
func (m *LogViewerModel) SetDeploymentID(deploymentID string) {
	// Store deployment ID for filtering - could be used in future for deployment-specific logs
	_ = deploymentID
}

// appName returns the current app name.
func (m LogViewerModel) AppName() string {
	return m.appName
}
