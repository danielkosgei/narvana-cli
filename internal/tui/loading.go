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

// LoadingState represents the loading state of an async operation.
// Implements design document section 12 - Loading States.
type LoadingState string

const (
	LoadingStateIdle    LoadingState = "idle"
	LoadingStateLoading LoadingState = "loading"
	LoadingStateSuccess LoadingState = "success"
	LoadingStateError   LoadingState = "error"
)

// ProgressInfo contains progress information for long operations.
type ProgressInfo struct {
	Current int
	Total   int
	Phase   string
	Message string
}

// AsyncOperation tracks the state of an async operation.
type AsyncOperation struct {
	State       LoadingState
	Progress    *ProgressInfo
	Error       error
	StartTime   time.Time
	CompletedAt *time.Time
}

// NewAsyncOperation creates a new async operation in idle state.
func NewAsyncOperation() *AsyncOperation {
	return &AsyncOperation{
		State: LoadingStateIdle,
	}
}

// Start marks the operation as loading.
func (a *AsyncOperation) Start() {
	a.State = LoadingStateLoading
	a.StartTime = time.Now()
	a.Error = nil
	a.CompletedAt = nil
}

// Complete marks the operation as successful.
func (a *AsyncOperation) Complete() {
	a.State = LoadingStateSuccess
	now := time.Now()
	a.CompletedAt = &now
}

// Fail marks the operation as failed.
func (a *AsyncOperation) Fail(err error) {
	a.State = LoadingStateError
	a.Error = err
	now := time.Now()
	a.CompletedAt = &now
}

// Reset resets the operation to idle state.
func (a *AsyncOperation) Reset() {
	a.State = LoadingStateIdle
	a.Progress = nil
	a.Error = nil
	a.CompletedAt = nil
}

// IsLoading returns true if the operation is in progress.
func (a *AsyncOperation) IsLoading() bool {
	return a.State == LoadingStateLoading
}

// Duration returns the duration of the operation.
func (a *AsyncOperation) Duration() time.Duration {
	if a.StartTime.IsZero() {
		return 0
	}
	if a.CompletedAt != nil {
		return a.CompletedAt.Sub(a.StartTime)
	}
	return time.Since(a.StartTime)
}

// LoadingSpinner renders an animated loading spinner.
// Implements Requirement 3.6 - Display loading spinner with status text.
type LoadingSpinner struct {
	spinner   spinner.Model
	message   string
	phase     string
	startTime time.Time
	showTime  bool

	// Styles
	spinnerStyle lipgloss.Style
	messageStyle lipgloss.Style
	phaseStyle   lipgloss.Style
	timeStyle    lipgloss.Style
}

// NewLoadingSpinner creates a new loading spinner.
func NewLoadingSpinner() LoadingSpinner {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = SpinnerStyle()

	return LoadingSpinner{
		spinner:   s,
		message:   "Loading...",
		phase:     "",
		startTime: time.Now(),
		showTime:  false,

		spinnerStyle: SpinnerStyle(),
		messageStyle: lipgloss.NewStyle().
			Foreground(ColorScheme.Foreground).
			MarginLeft(1),
		phaseStyle: lipgloss.NewStyle().
			Foreground(ColorScheme.Muted).
			Italic(true),
		timeStyle: lipgloss.NewStyle().
			Foreground(ColorScheme.Muted),
	}
}

// WithMessage sets the spinner message.
func (s LoadingSpinner) WithMessage(message string) LoadingSpinner {
	s.message = message
	return s
}

// WithPhase sets the current phase.
func (s LoadingSpinner) WithPhase(phase string) LoadingSpinner {
	s.phase = phase
	return s
}

// WithShowTime enables elapsed time display.
func (s LoadingSpinner) WithShowTime(show bool) LoadingSpinner {
	s.showTime = show
	return s
}

// Init initializes the spinner.
func (s LoadingSpinner) Init() tea.Cmd {
	return s.spinner.Tick
}

// Update handles spinner updates.
func (s LoadingSpinner) Update(msg tea.Msg) (LoadingSpinner, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		var cmd tea.Cmd
		s.spinner, cmd = s.spinner.Update(msg)
		return s, cmd
	}
	return s, nil
}

// View renders the spinner.
func (s LoadingSpinner) View() string {
	var b strings.Builder

	// Spinner and message
	b.WriteString(s.spinner.View())
	b.WriteString(s.messageStyle.Render(s.message))

	// Phase (if set)
	if s.phase != "" {
		b.WriteString("\n")
		b.WriteString("  ")
		b.WriteString(s.phaseStyle.Render(s.phase))
	}

	// Elapsed time (if enabled and > 5 seconds)
	if s.showTime {
		elapsed := time.Since(s.startTime)
		if elapsed > 5*time.Second {
			b.WriteString("\n")
			b.WriteString("  ")
			b.WriteString(s.timeStyle.Render(fmt.Sprintf("Elapsed: %s", formatDuration(elapsed))))
		}
	}

	return b.String()
}

// SetMessage sets the spinner message.
func (s *LoadingSpinner) SetMessage(message string) {
	s.message = message
}

// SetPhase sets the current phase.
func (s *LoadingSpinner) SetPhase(phase string) {
	s.phase = phase
}

// GetMessage returns the current message.
func (s LoadingSpinner) GetMessage() string {
	return s.message
}

// GetPhase returns the current phase.
func (s LoadingSpinner) GetPhase() string {
	return s.phase
}

// ResetStartTime resets the start time to now.
func (s *LoadingSpinner) ResetStartTime() {
	s.startTime = time.Now()
}

// formatDuration formats a duration for display.
func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%.0fs", d.Seconds())
	}
	minutes := int(d.Minutes())
	seconds := int(d.Seconds()) % 60
	return fmt.Sprintf("%dm %ds", minutes, seconds)
}

// LoadingModel represents a loading indicator overlay.
// This is the main loading component used throughout the TUI.
type LoadingModel struct {
	spinner LoadingSpinner
	visible bool

	// Styles
	containerStyle lipgloss.Style
}

// NewLoadingModel creates a new loading model.
func NewLoadingModel(message string) LoadingModel {
	return LoadingModel{
		spinner: NewLoadingSpinner().WithMessage(message).WithShowTime(true),
		visible: true,

		containerStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorScheme.Primary).
			Padding(1, 2).
			Align(lipgloss.Center),
	}
}

// Init initializes the loading model.
func (m LoadingModel) Init() tea.Cmd {
	return m.spinner.Init()
}

// Update handles messages for the loading model.
func (m LoadingModel) Update(msg tea.Msg) (LoadingModel, tea.Cmd) {
	newSpinner, cmd := m.spinner.Update(msg)
	m.spinner = newSpinner
	return m, cmd
}

// View renders the loading indicator.
func (m LoadingModel) View() string {
	if !m.visible {
		return ""
	}

	return m.containerStyle.Render(m.spinner.View())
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
	m.spinner.SetMessage(message)
}

// SetPhase sets the current phase.
func (m *LoadingModel) SetPhase(phase string) {
	m.spinner.SetPhase(phase)
}

// GetMessage returns the loading message.
func (m LoadingModel) GetMessage() string {
	return m.spinner.GetMessage()
}

// GetPhase returns the current phase.
func (m LoadingModel) GetPhase() string {
	return m.spinner.GetPhase()
}

// ResetStartTime resets the start time for elapsed time display.
func (m *LoadingModel) ResetStartTime() {
	m.spinner.ResetStartTime()
}

// LoadingStyles contains styles for loading components.
var LoadingStyles = struct {
	Spinner   lipgloss.Style
	Message   lipgloss.Style
	Phase     lipgloss.Style
	Time      lipgloss.Style
	Container lipgloss.Style
}{
	Spinner: SpinnerStyle(),
	Message: lipgloss.NewStyle().
		Foreground(ColorScheme.Foreground).
		MarginLeft(1),
	Phase: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted).
		Italic(true),
	Time: lipgloss.NewStyle().
		Foreground(ColorScheme.Muted),
	Container: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorScheme.Primary).
		Padding(1, 2).
		Align(lipgloss.Center),
}
