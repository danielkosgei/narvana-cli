// Package tui provides the interactive terminal user interface.
package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// BuildPhase represents a phase in the build process.
// Implements Requirements 7.1, 7.2 - Display build strategy and current build phase.
type BuildPhase string

const (
	PhaseDetecting       BuildPhase = "detecting"
	PhaseGenerating      BuildPhase = "generating"
	PhaseCalculatingHash BuildPhase = "calculating_hash"
	PhaseBuilding        BuildPhase = "building"
	PhasePushing         BuildPhase = "pushing"
	PhaseCompleted       BuildPhase = "completed"
	PhaseFailed          BuildPhase = "failed"
)

// PhaseOrder defines the canonical order of build phases.
// Property 17: Build Progress Phase Ordering - phases SHALL be displayed in this order.
var PhaseOrder = []BuildPhase{
	PhaseDetecting,
	PhaseGenerating,
	PhaseCalculatingHash,
	PhaseBuilding,
	PhasePushing,
	PhaseCompleted,
}

// GetPhaseIndex returns the index of a phase in the canonical order.
// Returns -1 if the phase is not found (e.g., PhaseFailed).
func GetPhaseIndex(phase BuildPhase) int {
	for i, p := range PhaseOrder {
		if p == phase {
			return i
		}
	}
	return -1
}

// IsPhaseAfter returns true if phase1 comes after phase2 in the canonical order.
func IsPhaseAfter(phase1, phase2 BuildPhase) bool {
	idx1 := GetPhaseIndex(phase1)
	idx2 := GetPhaseIndex(phase2)
	if idx1 == -1 || idx2 == -1 {
		return false
	}
	return idx1 > idx2
}

// PhaseStatus represents the status of a build phase.
type PhaseStatus string

const (
	PhaseStatusPending   PhaseStatus = "pending"
	PhaseStatusRunning   PhaseStatus = "running"
	PhaseStatusCompleted PhaseStatus = "completed"
	PhaseStatusFailed    PhaseStatus = "failed"
)

// BuildPhaseStatus tracks the status of a build phase.
type BuildPhaseStatus struct {
	Phase    BuildPhase
	Status   PhaseStatus
	Duration time.Duration
	Message  string
}

// BuildProgress represents the progress of a build.
type BuildProgress struct {
	Phase         BuildPhase
	Percent       int
	Message       string
	ElapsedTime   time.Duration
	EstimatedTime time.Duration
}


// BuildProgressModel displays build progress.
// Implements Requirements 7.1, 7.2 - Display build strategy and current build phase.
type BuildProgressModel struct {
	buildID       string
	serviceName   string
	buildStrategy string
	progress      *BuildProgress
	phases        []BuildPhaseStatus
	logs          []string
	showLogs      bool
	err           error
	cancelled     bool
	startTime     time.Time

	// Loading spinner
	spinner spinner.Model

	// Dimensions
	width  int
	height int

	// Styles
	titleStyle       lipgloss.Style
	phaseStyle       lipgloss.Style
	completedStyle   lipgloss.Style
	runningStyle     lipgloss.Style
	pendingStyle     lipgloss.Style
	failedStyle      lipgloss.Style
	progressBarStyle lipgloss.Style
	timeStyle        lipgloss.Style
	logStyle         lipgloss.Style
	helpStyle        lipgloss.Style
	containerStyle   lipgloss.Style
}

// BuildProgressUpdateMsg is sent when build progress is updated.
type BuildProgressUpdateMsg struct {
	BuildID  string
	Progress *BuildProgress
	Phases   []BuildPhaseStatus
}

// BuildProgressCompleteMsg is sent when build completes.
type BuildProgressCompleteMsg struct {
	BuildID string
	Success bool
	URL     string
	Error   string
}

// BuildProgressCancelledMsg is sent when build is cancelled.
type BuildProgressCancelledMsg struct {
	BuildID string
}

// BuildProgressLogMsg is sent when a new log entry is received.
type BuildProgressLogMsg struct {
	BuildID string
	Message string
}

// NewBuildProgressModel creates a new build progress model.
func NewBuildProgressModel(buildID, serviceName, buildStrategy string) BuildProgressModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	// Initialize phases with pending status
	phases := make([]BuildPhaseStatus, len(PhaseOrder)-1) // Exclude "completed" from display
	for i, phase := range PhaseOrder[:len(PhaseOrder)-1] {
		phases[i] = BuildPhaseStatus{
			Phase:  phase,
			Status: PhaseStatusPending,
		}
	}

	return BuildProgressModel{
		buildID:       buildID,
		serviceName:   serviceName,
		buildStrategy: buildStrategy,
		progress:      nil,
		phases:        phases,
		logs:          []string{},
		showLogs:      false,
		err:           nil,
		cancelled:     false,
		startTime:     time.Now(),
		spinner:       s,
		width:         80,
		height:        24,

		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1),
		phaseStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")),
		completedStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")),
		runningStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")),
		pendingStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")),
		failedStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")),
		progressBarStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("205")),
		timeStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")),
		logStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			Background(lipgloss.Color("235")).
			Padding(0, 1),
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1),
		containerStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("205")).
			Padding(1, 2),
	}
}

// Init initializes the build progress model.
func (m BuildProgressModel) Init() tea.Cmd {
	return m.spinner.Tick
}

// Update handles messages for the build progress model.
func (m BuildProgressModel) Update(msg tea.Msg) (BuildProgressModel, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case BuildProgressUpdateMsg:
		if msg.BuildID == m.buildID {
			m.progress = msg.Progress
			if msg.Phases != nil {
				m.phases = msg.Phases
			}
		}
		return m, nil

	case BuildProgressLogMsg:
		if msg.BuildID == m.buildID {
			m.logs = append(m.logs, msg.Message)
			// Keep only last 100 log lines
			if len(m.logs) > 100 {
				m.logs = m.logs[len(m.logs)-100:]
			}
		}
		return m, nil

	case BuildProgressCompleteMsg:
		if msg.BuildID == m.buildID {
			if msg.Success {
				// Mark all phases as completed
				for i := range m.phases {
					m.phases[i].Status = PhaseStatusCompleted
				}
			} else {
				// Mark current phase as failed
				for i := range m.phases {
					if m.phases[i].Status == PhaseStatusRunning {
						m.phases[i].Status = PhaseStatusFailed
						break
					}
				}
				m.err = fmt.Errorf("%s", msg.Error)
			}
		}
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "l", "L":
			// Toggle log viewing (Requirement 7.2)
			m.showLogs = !m.showLogs
			return m, nil

		case "x", "X", "esc":
			// Cancel build
			m.cancelled = true
			return m, func() tea.Msg {
				return BuildProgressCancelledMsg{BuildID: m.buildID}
			}
		}
	}

	return m, nil
}


// View renders the build progress.
// Implements Requirements 7.1, 7.2 - Display build strategy and current build phase.
func (m BuildProgressModel) View() string {
	var b strings.Builder

	// Title with service name
	title := fmt.Sprintf("Build Progress: %s", m.serviceName)
	b.WriteString(m.titleStyle.Render(title))
	b.WriteString("\n\n")

	// Build strategy info (Requirement 7.1)
	if m.buildStrategy != "" {
		b.WriteString(m.phaseStyle.Render("Strategy: "))
		b.WriteString(m.completedStyle.Render(m.buildStrategy))
		b.WriteString("\n\n")
	}

	// Phases display (Requirement 7.2)
	for _, phase := range m.phases {
		b.WriteString(m.renderPhase(phase))
		b.WriteString("\n")
	}

	// Progress bar for current phase
	if m.progress != nil && m.progress.Percent > 0 && m.progress.Percent < 100 {
		b.WriteString("\n")
		b.WriteString(m.renderProgressBar(m.progress.Percent))
		b.WriteString("\n")
		if m.progress.Message != "" {
			b.WriteString("  ")
			b.WriteString(m.pendingStyle.Render(m.progress.Message))
			b.WriteString("\n")
		}
	}

	// Timing information
	b.WriteString("\n")
	elapsed := time.Since(m.startTime).Round(time.Second)
	timeInfo := fmt.Sprintf("Elapsed: %s", elapsed)
	if m.progress != nil && m.progress.EstimatedTime > 0 {
		remaining := m.progress.EstimatedTime - elapsed
		if remaining > 0 {
			timeInfo += fmt.Sprintf("  |  Estimated: %s remaining", remaining.Round(time.Second))
		}
	}
	b.WriteString(m.timeStyle.Render(timeInfo))
	b.WriteString("\n")

	// Log section (Requirement 7.2 - log viewing toggle)
	if m.showLogs && len(m.logs) > 0 {
		b.WriteString("\n")
		b.WriteString(m.phaseStyle.Render("─── Logs ───"))
		b.WriteString("\n")
		// Show last 10 log lines
		startIdx := 0
		if len(m.logs) > 10 {
			startIdx = len(m.logs) - 10
		}
		for _, log := range m.logs[startIdx:] {
			b.WriteString(m.logStyle.Render(log))
			b.WriteString("\n")
		}
	}

	// Error display (Requirement 7.3)
	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(m.failedStyle.Render("✗ Build Failed"))
		b.WriteString("\n")
		b.WriteString(m.failedStyle.Render(m.err.Error()))
		b.WriteString("\n")
	}

	// Help
	b.WriteString("\n")
	helpText := "[L] View Logs • [X] Cancel"
	if m.showLogs {
		helpText = "[L] Hide Logs • [X] Cancel"
	}
	b.WriteString(m.helpStyle.Render(helpText))

	return m.containerStyle.Render(b.String())
}

// renderPhase renders a single phase with its status.
func (m BuildProgressModel) renderPhase(phase BuildPhaseStatus) string {
	var icon string
	var style lipgloss.Style

	switch phase.Status {
	case PhaseStatusCompleted:
		icon = "✓"
		style = m.completedStyle
	case PhaseStatusRunning:
		icon = m.spinner.View()
		style = m.runningStyle
	case PhaseStatusFailed:
		icon = "✗"
		style = m.failedStyle
	default:
		icon = "○"
		style = m.pendingStyle
	}

	phaseName := m.formatPhaseName(phase.Phase)
	result := fmt.Sprintf("%s %s", icon, style.Render(phaseName))

	// Add duration for completed phases
	if phase.Status == PhaseStatusCompleted && phase.Duration > 0 {
		result += m.timeStyle.Render(fmt.Sprintf(" (%s)", phase.Duration.Round(time.Millisecond*100)))
	}

	// Add message for running phase
	if phase.Status == PhaseStatusRunning && phase.Message != "" {
		result += "\n  " + m.pendingStyle.Render(phase.Message)
	}

	return result
}

// formatPhaseName converts a phase constant to a human-readable name.
func (m BuildProgressModel) formatPhaseName(phase BuildPhase) string {
	switch phase {
	case PhaseDetecting:
		return "Detection"
	case PhaseGenerating:
		return "Generating Flake"
	case PhaseCalculatingHash:
		return "Calculating Hash"
	case PhaseBuilding:
		return "Building"
	case PhasePushing:
		return "Pushing to Cache"
	case PhaseCompleted:
		return "Completed"
	case PhaseFailed:
		return "Failed"
	default:
		return string(phase)
	}
}

// renderProgressBar renders a progress bar.
func (m BuildProgressModel) renderProgressBar(percent int) string {
	width := 30
	filled := width * percent / 100
	empty := width - filled

	bar := strings.Repeat("█", filled) + strings.Repeat("░", empty)
	return fmt.Sprintf("  %s %d%%", m.progressBarStyle.Render(bar), percent)
}

// GetBuildID returns the build ID.
func (m BuildProgressModel) GetBuildID() string {
	return m.buildID
}

// GetServiceName returns the service name.
func (m BuildProgressModel) GetServiceName() string {
	return m.serviceName
}

// GetBuildStrategy returns the build strategy.
func (m BuildProgressModel) GetBuildStrategy() string {
	return m.buildStrategy
}

// GetProgress returns the current progress.
func (m BuildProgressModel) GetProgress() *BuildProgress {
	return m.progress
}

// GetPhases returns the build phases.
func (m BuildProgressModel) GetPhases() []BuildPhaseStatus {
	return m.phases
}

// GetLogs returns the build logs.
func (m BuildProgressModel) GetLogs() []string {
	return m.logs
}

// IsShowingLogs returns true if logs are being displayed.
func (m BuildProgressModel) IsShowingLogs() bool {
	return m.showLogs
}

// IsCancelled returns true if the build was cancelled.
func (m BuildProgressModel) IsCancelled() bool {
	return m.cancelled
}

// GetError returns any error that occurred.
func (m BuildProgressModel) GetError() error {
	return m.err
}

// SetProgress sets the build progress (for testing).
func (m *BuildProgressModel) SetProgress(progress *BuildProgress) {
	m.progress = progress
}

// SetPhases sets the build phases (for testing).
func (m *BuildProgressModel) SetPhases(phases []BuildPhaseStatus) {
	m.phases = phases
}

// SetLogs sets the build logs (for testing).
func (m *BuildProgressModel) SetLogs(logs []string) {
	m.logs = logs
}

// SetShowLogs sets the log visibility (for testing).
func (m *BuildProgressModel) SetShowLogs(show bool) {
	m.showLogs = show
}

// SetError sets an error (for testing).
func (m *BuildProgressModel) SetError(err error) {
	m.err = err
}

// UpdatePhaseStatus updates the status of a specific phase.
func (m *BuildProgressModel) UpdatePhaseStatus(phase BuildPhase, status PhaseStatus, message string, duration time.Duration) {
	for i := range m.phases {
		if m.phases[i].Phase == phase {
			m.phases[i].Status = status
			m.phases[i].Message = message
			m.phases[i].Duration = duration
			break
		}
	}
}

// AdvanceToPhase marks all phases up to and including the given phase as completed,
// and sets the given phase as running.
func (m *BuildProgressModel) AdvanceToPhase(phase BuildPhase) {
	targetIdx := GetPhaseIndex(phase)
	if targetIdx == -1 {
		return
	}

	for i := range m.phases {
		phaseIdx := GetPhaseIndex(m.phases[i].Phase)
		if phaseIdx < targetIdx {
			m.phases[i].Status = PhaseStatusCompleted
		} else if phaseIdx == targetIdx {
			m.phases[i].Status = PhaseStatusRunning
		} else {
			m.phases[i].Status = PhaseStatusPending
		}
	}
}

// MarkAllCompleted marks all phases as completed.
func (m *BuildProgressModel) MarkAllCompleted() {
	for i := range m.phases {
		m.phases[i].Status = PhaseStatusCompleted
	}
}

// MarkFailed marks the current running phase as failed.
func (m *BuildProgressModel) MarkFailed(errMsg string) {
	m.err = fmt.Errorf("%s", errMsg)
	for i := range m.phases {
		if m.phases[i].Status == PhaseStatusRunning {
			m.phases[i].Status = PhaseStatusFailed
			break
		}
	}
}

// AddLog adds a log message.
func (m *BuildProgressModel) AddLog(message string) {
	m.logs = append(m.logs, message)
	// Keep only last 100 log lines
	if len(m.logs) > 100 {
		m.logs = m.logs[len(m.logs)-100:]
	}
}
