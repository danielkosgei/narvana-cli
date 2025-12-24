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
	streaming   bool // whether we're streaming logs
	err         error
	width       int
	height      int
	apiClient   api.Client
	spinner     spinner.Model
	searching   bool // whether search input is active
	autoScroll  bool // auto-scroll to bottom on new logs

	// Streaming context
	streamCtx    context.Context
	streamCancel context.CancelFunc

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

// logStreamMsg is sent when a new log entry arrives from streaming.
type logStreamMsg struct {
	entry api.LogEntry
}

// logStreamErrorMsg is sent when log streaming encounters an error.
type logStreamErrorMsg struct {
	err error
}

// logStreamEndedMsg is sent when log streaming ends.
type logStreamEndedMsg struct{}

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
		streaming:   false,
		autoScroll:  true, // Auto-scroll enabled by default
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
	return tea.Batch(m.spinner.Tick, m.startLogStream())
}

// startLogStream starts streaming logs from the API.
func (m LogViewerModel) startLogStream() tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return logsLoadedMsg{logs: []api.LogEntry{}, err: nil}
		}

		// First, load existing logs
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		opts := api.LogOptions{
			Service: m.filter,
			Tail:    500, // Get more logs initially
		}
		logs, err := m.apiClient.GetLogs(ctx, m.appName, opts)
		return logsLoadedMsg{logs: logs, err: err}
	}
}

// streamLogs starts the log streaming goroutine.
func (m *LogViewerModel) streamLogs() tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return logStreamEndedMsg{}
		}

		// Create a new context for streaming
		ctx, cancel := context.WithCancel(context.Background())
		m.streamCtx = ctx
		m.streamCancel = cancel

		opts := api.LogOptions{
			Service: m.filter,
			Follow:  true,
		}

		ch, err := m.apiClient.StreamLogs(ctx, m.appName, opts)
		if err != nil {
			return logStreamErrorMsg{err: err}
		}

		// Read from the channel and send messages
		// This runs in a goroutine managed by bubbletea
		entry, ok := <-ch
		if !ok {
			return logStreamEndedMsg{}
		}
		return logStreamMsg{entry: entry}
	}
}

// loadLogs fetches logs from the API (legacy, kept for compatibility).
func (m LogViewerModel) loadLogs() tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return logsLoadedMsg{logs: []api.LogEntry{}, err: nil}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		opts := api.LogOptions{
			Service: m.filter,
			Tail:    500, // Increased from 100 to show more logs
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
		// Use most of the screen for logs - minimal header/footer
		headerHeight := 3  // Title + info bar
		footerHeight := 1  // Help line
		viewportWidth := msg.Width
		viewportHeight := msg.Height - headerHeight - footerHeight
		if viewportHeight < 5 {
			viewportHeight = 5
		}
		if viewportWidth < 40 {
			viewportWidth = 40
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
			// Auto-scroll to bottom after loading
			if m.autoScroll {
				m.viewport.GotoBottom()
			}
			// Start streaming after initial load
			m.streaming = true
			cmds = append(cmds, m.streamLogs())
		}
		return m, tea.Batch(cmds...)

	case logStreamMsg:
		// Add new log entry
		m.logs = append(m.logs, msg.entry)
		// Keep only last 1000 entries to prevent memory issues
		if len(m.logs) > 1000 {
			m.logs = m.logs[len(m.logs)-1000:]
		}
		m.updateViewportContent()
		// Auto-scroll to bottom if enabled
		if m.autoScroll {
			m.viewport.GotoBottom()
		}
		// Continue streaming
		if m.streaming {
			cmds = append(cmds, m.streamLogs())
		}
		return m, tea.Batch(cmds...)

	case logStreamErrorMsg:
		// Log streaming error - show but don't stop
		m.streaming = false
		// Could retry after a delay
		return m, nil

	case logStreamEndedMsg:
		m.streaming = false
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
		// Stop streaming before quitting
		if m.streamCancel != nil {
			m.streamCancel()
		}
		return m, tea.Quit

	case "esc", "backspace":
		// Stop streaming and navigate back
		if m.streamCancel != nil {
			m.streamCancel()
		}
		m.streaming = false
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

	case "a":
		// Toggle auto-scroll
		m.autoScroll = !m.autoScroll
		if m.autoScroll {
			m.viewport.GotoBottom()
		}
		return m, nil

	case "g":
		// Go to top (disable auto-scroll)
		m.autoScroll = false
		m.viewport.GotoTop()
		return m, nil

	case "G":
		// Go to bottom (enable auto-scroll)
		m.autoScroll = true
		m.viewport.GotoBottom()
		return m, nil

	case "j", "down":
		m.autoScroll = false // Disable auto-scroll when manually scrolling
		m.viewport.LineDown(1)
		return m, nil

	case "k", "up":
		m.autoScroll = false // Disable auto-scroll when manually scrolling
		m.viewport.LineUp(1)
		return m, nil

	case "ctrl+d":
		m.autoScroll = false
		m.viewport.HalfViewDown()
		return m, nil

	case "ctrl+u":
		m.autoScroll = false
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

	// Title with streaming indicator
	title := fmt.Sprintf("📋 Logs: %s", m.appName)
	if m.streaming {
		title += " 🔴 LIVE"
	}
	b.WriteString(m.titleStyle.Render(title))
	b.WriteString("\n")

	// Info bar (filter, search, and streaming status)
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

	// Viewport with logs (takes most of the screen)
	b.WriteString(m.viewport.View())
	b.WriteString("\n")

	// Help - compact single line
	if m.searching {
		b.WriteString(m.helpStyle.Render("enter apply • esc cancel"))
	} else {
		autoScrollStatus := "off"
		if m.autoScroll {
			autoScrollStatus = "on"
		}
		b.WriteString(m.helpStyle.Render(fmt.Sprintf("↑↓ scroll • g/G top/bottom • a auto-scroll(%s) • / search • r refresh • esc back", autoScrollStatus)))
	}

	return b.String()
}

// renderInfoBar renders the info bar showing filter and search status.
func (m LogViewerModel) renderInfoBar() string {
	var parts []string

	// Log count
	parts = append(parts, m.infoStyle.Render(fmt.Sprintf("%d entries", len(m.logs))))

	// Streaming status
	if m.streaming {
		parts = append(parts, lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Render("● streaming"))
	}

	// Auto-scroll status
	if m.autoScroll {
		parts = append(parts, m.infoStyle.Render("auto-scroll: on"))
	}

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

// IsStreaming returns whether log streaming is active.
func (m LogViewerModel) IsStreaming() bool {
	return m.streaming
}

// IsAutoScrolling returns whether auto-scroll is enabled.
func (m LogViewerModel) IsAutoScrolling() bool {
	return m.autoScroll
}

// StopStreaming stops the log streaming.
func (m *LogViewerModel) StopStreaming() {
	if m.streamCancel != nil {
		m.streamCancel()
	}
	m.streaming = false
}
