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

// DetectionResultsModel displays detection results.
// Implements Requirements 3.3, 3.4 - Display strategy, framework, version, confidence and warnings.
type DetectionResultsModel struct {
	result    *api.DetectionResult
	accepted  bool
	loading   bool
	err       error
	cancelled bool

	// API client for detection
	apiClient api.Client
	gitRepo   string

	// Loading spinner
	spinner spinner.Model

	// Styles
	titleStyle       lipgloss.Style
	labelStyle       lipgloss.Style
	valueStyle       lipgloss.Style
	successStyle     lipgloss.Style
	warningStyle     lipgloss.Style
	errorStyle       lipgloss.Style
	helpStyle        lipgloss.Style
	containerStyle   lipgloss.Style
	sectionStyle     lipgloss.Style
	confidenceStyle  lipgloss.Style
}

// DetectionCompleteMsg is sent when detection completes successfully.
type DetectionCompleteMsg struct {
	Result *api.DetectionResult
}

// DetectionErrorMsg is sent when detection fails.
type DetectionErrorMsg struct {
	Error error
}

// DetectionAcceptedMsg is sent when the user accepts detection results.
type DetectionAcceptedMsg struct {
	Result *api.DetectionResult
}

// DetectionCancelledMsg is sent when detection is cancelled.
type DetectionCancelledMsg struct{}

// NewDetectionResultsModel creates a new detection results model.
func NewDetectionResultsModel(client api.Client, gitRepo string) DetectionResultsModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return DetectionResultsModel{
		result:    nil,
		accepted:  false,
		loading:   true,
		err:       nil,
		cancelled: false,
		apiClient: client,
		gitRepo:   gitRepo,
		spinner:   s,

		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1),
		labelStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Width(16),
		valueStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")),
		successStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")).
			Bold(true),
		warningStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")),
		errorStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true),
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1),
		containerStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("205")).
			Padding(1, 2),
		sectionStyle: lipgloss.NewStyle().
			MarginTop(1).
			MarginBottom(1),
		confidenceStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")),
	}
}


// Init initializes the detection results model and starts detection.
func (m DetectionResultsModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.detectBuildStrategy())
}

// detectBuildStrategy calls the detection API.
// Implements Requirement 3.2 - Call DetectBuildStrategy API.
func (m DetectionResultsModel) detectBuildStrategy() tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return DetectionErrorMsg{Error: &api.CLIError{
				Code:    api.ErrConnection,
				Message: "API client not initialized",
			}}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		result, err := m.apiClient.DetectBuildStrategy(ctx, m.gitRepo)
		if err != nil {
			return DetectionErrorMsg{Error: err}
		}
		return DetectionCompleteMsg{Result: result}
	}
}

// Update handles messages for the detection results model.
func (m DetectionResultsModel) Update(msg tea.Msg) (DetectionResultsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		if m.loading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}

	case DetectionCompleteMsg:
		m.loading = false
		m.result = msg.Result
		return m, nil

	case DetectionErrorMsg:
		m.loading = false
		m.err = msg.Error
		return m, nil

	case tea.KeyMsg:
		if m.loading {
			// Only allow escape during loading
			if msg.String() == "esc" {
				m.cancelled = true
				return m, func() tea.Msg {
					return DetectionCancelledMsg{}
				}
			}
			return m, nil
		}

		switch msg.String() {
		case "a", "A":
			// Accept results
			if m.result != nil {
				m.accepted = true
				return m, func() tea.Msg {
					return DetectionAcceptedMsg{Result: m.result}
				}
			}

		case "d", "D":
			// Detect again
			m.loading = true
			m.err = nil
			m.result = nil
			return m, tea.Batch(m.spinner.Tick, m.detectBuildStrategy())

		case "esc":
			// Cancel
			m.cancelled = true
			return m, func() tea.Msg {
				return DetectionCancelledMsg{}
			}
		}
	}

	return m, nil
}

// View renders the detection results.
func (m DetectionResultsModel) View() string {
	var b strings.Builder

	// Title
	b.WriteString(m.titleStyle.Render("Detection Results"))
	b.WriteString("\n\n")

	// Loading state
	if m.loading {
		b.WriteString(m.spinner.View())
		b.WriteString(" Detecting build strategy...")
		b.WriteString("\n\n")
		b.WriteString(m.helpStyle.Render("esc cancel"))
		return m.containerStyle.Render(b.String())
	}

	// Error state
	if m.err != nil {
		b.WriteString(m.errorStyle.Render("✗ Detection Failed"))
		b.WriteString("\n\n")
		b.WriteString(m.errorStyle.Render(m.err.Error()))
		b.WriteString("\n\n")
		b.WriteString(m.helpStyle.Render("[D] Detect Again • esc cancel"))
		return m.containerStyle.Render(b.String())
	}

	// No result
	if m.result == nil {
		b.WriteString("No detection results available")
		b.WriteString("\n\n")
		b.WriteString(m.helpStyle.Render("[D] Detect • esc cancel"))
		return m.containerStyle.Render(b.String())
	}

	// Success header
	b.WriteString(m.successStyle.Render("✓ Strategy Detected"))
	b.WriteString("\n\n")

	// Strategy info
	b.WriteString(m.labelStyle.Render("Strategy:"))
	b.WriteString(m.valueStyle.Render(string(m.result.Strategy)))
	b.WriteString("\n")

	b.WriteString(m.labelStyle.Render("Framework:"))
	b.WriteString(m.valueStyle.Render(m.result.Framework))
	b.WriteString("\n")

	if m.result.Version != "" {
		b.WriteString(m.labelStyle.Render("Version:"))
		b.WriteString(m.valueStyle.Render(m.result.Version))
		b.WriteString("\n")
	}

	// Confidence
	b.WriteString(m.labelStyle.Render("Confidence:"))
	confidenceStr := fmt.Sprintf("%.0f%%", m.result.Confidence*100)
	if m.result.Confidence >= 0.8 {
		b.WriteString(m.confidenceStyle.Render(confidenceStr))
	} else if m.result.Confidence >= 0.5 {
		b.WriteString(m.warningStyle.Render(confidenceStr))
	} else {
		b.WriteString(m.errorStyle.Render(confidenceStr))
	}
	b.WriteString("\n")

	// Suggested configuration section
	b.WriteString("\n")
	b.WriteString(m.sectionStyle.Render("📦 Suggested Configuration"))
	b.WriteString("\n")

	b.WriteString(m.labelStyle.Render("Build Type:"))
	buildTypeStr := string(m.result.RecommendedBuildType)
	if m.result.RecommendedBuildType == api.BuildTypePureNix {
		buildTypeStr += " (recommended)"
	}
	b.WriteString(m.valueStyle.Render(buildTypeStr))
	b.WriteString("\n")

	// Entry points
	if len(m.result.EntryPoints) > 0 {
		b.WriteString(m.labelStyle.Render("Entry Points:"))
		if len(m.result.EntryPoints) == 1 {
			b.WriteString(m.valueStyle.Render(m.result.EntryPoints[0]))
		} else {
			b.WriteString(m.valueStyle.Render(fmt.Sprintf("%d detected", len(m.result.EntryPoints))))
		}
		b.WriteString("\n")
	}

	// Warnings section (Requirement 3.4)
	if len(m.result.Warnings) > 0 {
		b.WriteString("\n")
		b.WriteString(m.warningStyle.Render("⚠ Warnings"))
		b.WriteString("\n")
		for _, warning := range m.result.Warnings {
			b.WriteString("  • ")
			b.WriteString(m.warningStyle.Render(warning))
			b.WriteString("\n")
		}
	}

	// Help
	b.WriteString("\n")
	b.WriteString(m.helpStyle.Render("[A] Accept • [D] Detect Again • esc cancel"))

	return m.containerStyle.Render(b.String())
}

// IsLoading returns true if detection is in progress.
func (m DetectionResultsModel) IsLoading() bool {
	return m.loading
}

// IsAccepted returns true if results were accepted.
func (m DetectionResultsModel) IsAccepted() bool {
	return m.accepted
}

// IsCancelled returns true if detection was cancelled.
func (m DetectionResultsModel) IsCancelled() bool {
	return m.cancelled
}

// GetResult returns the detection result.
func (m DetectionResultsModel) GetResult() *api.DetectionResult {
	return m.result
}

// GetError returns any error that occurred.
func (m DetectionResultsModel) GetError() error {
	return m.err
}

// SetResult sets the detection result (for testing or pre-population).
func (m *DetectionResultsModel) SetResult(result *api.DetectionResult) {
	m.result = result
	m.loading = false
	m.err = nil
}


// PopulateFormFromDetection populates form state from detection results.
// Implements Requirement 3.5 - Populate strategy, build type, config fields.
func PopulateFormFromDetection(result *api.DetectionResult) *AddServiceFormState {
	if result == nil {
		return nil
	}

	state := &AddServiceFormState{
		BuildStrategy:   result.Strategy,
		BuildType:       result.RecommendedBuildType,
		BuildConfig:     &api.BuildConfig{},
		DetectionResult: result,
	}

	// Populate build config from suggested config
	if result.SuggestedConfig != nil {
		// Go-specific
		if v, ok := result.SuggestedConfig["go_version"].(string); ok {
			state.BuildConfig.GoVersion = v
		}
		if v, ok := result.SuggestedConfig["cgo_enabled"].(bool); ok {
			state.BuildConfig.CGOEnabled = v
		}

		// Node-specific
		if v, ok := result.SuggestedConfig["node_version"].(string); ok {
			state.BuildConfig.NodeVersion = v
		}
		if v, ok := result.SuggestedConfig["package_manager"].(string); ok {
			state.BuildConfig.PackageManager = v
		}

		// Rust-specific
		if v, ok := result.SuggestedConfig["rust_edition"].(string); ok {
			state.BuildConfig.RustEdition = v
		}

		// Python-specific
		if v, ok := result.SuggestedConfig["python_version"].(string); ok {
			state.BuildConfig.PythonVersion = v
		}

		// Common options
		if v, ok := result.SuggestedConfig["build_command"].(string); ok {
			state.BuildConfig.BuildCommand = v
		}
		if v, ok := result.SuggestedConfig["start_command"].(string); ok {
			state.BuildConfig.StartCommand = v
		}
		if v, ok := result.SuggestedConfig["entry_point"].(string); ok {
			state.BuildConfig.EntryPoint = v
		}
	}

	// Handle entry points
	if len(result.EntryPoints) == 1 {
		// Auto-select single entry point (Requirement 10.5)
		state.SelectedEntryPoint = result.EntryPoints[0]
		state.BuildConfig.EntryPoint = result.EntryPoints[0]
	} else if len(result.EntryPoints) > 1 {
		// Multiple entry points - user needs to select
		// Default to first one but mark as needing selection
		state.SelectedEntryPoint = result.EntryPoints[0]
		state.BuildConfig.EntryPoint = result.EntryPoints[0]
	}

	return state
}

// AddServiceFormState tracks the state of the add service form.
// This is used to populate form fields from detection results and templates.
type AddServiceFormState struct {
	// Basic fields
	Name        string
	GitRepo     string
	GitRef      string
	FlakeOutput string
	FlakeURI    string
	Image       string

	// Build strategy
	BuildStrategy api.BuildStrategy
	BuildType     api.BuildType
	BuildConfig   *api.BuildConfig

	// Detection state
	DetectionResult *api.DetectionResult
	DetectionError  error

	// Entry point selection
	SelectedEntryPoint string

	// Port configuration (from templates)
	DefaultPort int

	// Validation state
	ValidationErrors map[string]string
}

// NewAddServiceFormState creates a new form state with default values.
func NewAddServiceFormState() *AddServiceFormState {
	return &AddServiceFormState{
		BuildStrategy:    api.BuildStrategyFlake,
		BuildType:        api.BuildTypePureNix,
		BuildConfig:      &api.BuildConfig{},
		ValidationErrors: make(map[string]string),
	}
}

// ApplyDetectionToFormState applies detection results to an existing form state.
// This preserves user-entered values while updating detected fields.
func ApplyDetectionToFormState(state *AddServiceFormState, result *api.DetectionResult) {
	if result == nil || state == nil {
		return
	}

	// Update strategy and build type
	state.BuildStrategy = result.Strategy
	state.BuildType = result.RecommendedBuildType
	state.DetectionResult = result

	// Initialize build config if nil
	if state.BuildConfig == nil {
		state.BuildConfig = &api.BuildConfig{}
	}

	// Apply suggested config
	if result.SuggestedConfig != nil {
		// Go-specific
		if v, ok := result.SuggestedConfig["go_version"].(string); ok {
			state.BuildConfig.GoVersion = v
		}
		if v, ok := result.SuggestedConfig["cgo_enabled"].(bool); ok {
			state.BuildConfig.CGOEnabled = v
		}

		// Node-specific
		if v, ok := result.SuggestedConfig["node_version"].(string); ok {
			state.BuildConfig.NodeVersion = v
		}
		if v, ok := result.SuggestedConfig["package_manager"].(string); ok {
			state.BuildConfig.PackageManager = v
		}

		// Rust-specific
		if v, ok := result.SuggestedConfig["rust_edition"].(string); ok {
			state.BuildConfig.RustEdition = v
		}

		// Python-specific
		if v, ok := result.SuggestedConfig["python_version"].(string); ok {
			state.BuildConfig.PythonVersion = v
		}

		// Common options
		if v, ok := result.SuggestedConfig["build_command"].(string); ok {
			state.BuildConfig.BuildCommand = v
		}
		if v, ok := result.SuggestedConfig["start_command"].(string); ok {
			state.BuildConfig.StartCommand = v
		}
		if v, ok := result.SuggestedConfig["entry_point"].(string); ok {
			state.BuildConfig.EntryPoint = v
		}
	}

	// Handle entry points
	if len(result.EntryPoints) == 1 {
		state.SelectedEntryPoint = result.EntryPoints[0]
		state.BuildConfig.EntryPoint = result.EntryPoints[0]
	} else if len(result.EntryPoints) > 1 && state.SelectedEntryPoint == "" {
		// Default to first entry point if not already selected
		state.SelectedEntryPoint = result.EntryPoints[0]
		state.BuildConfig.EntryPoint = result.EntryPoints[0]
	}
}

// HasMultipleEntryPoints returns true if detection found multiple entry points.
func (s *AddServiceFormState) HasMultipleEntryPoints() bool {
	if s.DetectionResult == nil {
		return false
	}
	return len(s.DetectionResult.EntryPoints) > 1
}

// GetEntryPoints returns the detected entry points.
func (s *AddServiceFormState) GetEntryPoints() []string {
	if s.DetectionResult == nil {
		return nil
	}
	return s.DetectionResult.EntryPoints
}

// GetWarnings returns the detection warnings.
func (s *AddServiceFormState) GetWarnings() []string {
	if s.DetectionResult == nil {
		return nil
	}
	return s.DetectionResult.Warnings
}
