// Package tui provides the interactive terminal user interface.
package tui

import (
	"context"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/narvanalabs/narvana-cli/internal/api"
)

// PreviewModel displays generated flake.nix for review.
// Implements Requirements 11.3 - Display flake content in scrollable viewport with warnings.
type PreviewModel struct {
	flakeContent string
	warnings     []string
	viewport     viewport.Model
	accepted     bool
	loading      bool
	err          error
	cancelled    bool

	// API client for preview
	apiClient   api.Client
	buildConfig *api.BuildConfig
	gitRepo     string
	strategy    api.BuildStrategy

	// Loading spinner
	spinner spinner.Model

	// Dimensions
	width  int
	height int

	// Styles
	titleStyle     lipgloss.Style
	contentStyle   lipgloss.Style
	warningStyle   lipgloss.Style
	errorStyle     lipgloss.Style
	helpStyle      lipgloss.Style
	containerStyle lipgloss.Style
	codeStyle      lipgloss.Style
}

// PreviewCompleteMsg is sent when preview generation completes successfully.
type PreviewCompleteMsg struct {
	FlakeContent string
	Warnings     []string
}

// PreviewErrorMsg is sent when preview generation fails.
type PreviewErrorMsg struct {
	Error error
}

// PreviewAcceptedMsg is sent when the user accepts the preview.
type PreviewAcceptedMsg struct {
	FlakeContent string
}

// PreviewCancelledMsg is sent when preview is cancelled.
type PreviewCancelledMsg struct{}

// PreviewEditMsg is sent when the user wants to edit configuration.
type PreviewEditMsg struct{}


// NewPreviewModel creates a new preview model.
func NewPreviewModel(client api.Client, gitRepo string, strategy api.BuildStrategy, config *api.BuildConfig) PreviewModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	vp := viewport.New(80, 20)
	vp.SetContent("")

	return PreviewModel{
		flakeContent: "",
		warnings:     nil,
		viewport:     vp,
		accepted:     false,
		loading:      true,
		err:          nil,
		cancelled:    false,
		apiClient:    client,
		buildConfig:  config,
		gitRepo:      gitRepo,
		strategy:     strategy,
		spinner:      s,
		width:        80,
		height:       24,

		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1),
		contentStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")),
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
		codeStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")),
	}
}

// NewPreviewModelWithContent creates a preview model with pre-loaded content.
// This is useful for testing or when content is already available.
func NewPreviewModelWithContent(flakeContent string, warnings []string) PreviewModel {
	vp := viewport.New(80, 20)
	vp.SetContent(flakeContent)

	return PreviewModel{
		flakeContent: flakeContent,
		warnings:     warnings,
		viewport:     vp,
		accepted:     false,
		loading:      false,
		err:          nil,
		cancelled:    false,
		width:        80,
		height:       24,

		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1),
		contentStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")),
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
		codeStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")),
	}
}

// Init initializes the preview model and starts preview generation.
func (m PreviewModel) Init() tea.Cmd {
	if m.loading && m.apiClient != nil {
		return tea.Batch(m.spinner.Tick, m.generatePreview())
	}
	return nil
}


// PreviewRequest represents a request to generate a flake preview.
type PreviewRequest struct {
	GitRepo       string            `json:"git_repo"`
	BuildStrategy api.BuildStrategy `json:"build_strategy"`
	BuildConfig   *api.BuildConfig  `json:"build_config,omitempty"`
}

// PreviewResponse represents the response from the preview API.
type PreviewResponse struct {
	FlakeContent string   `json:"flake_content"`
	Warnings     []string `json:"warnings,omitempty"`
}

// generatePreview calls the preview API.
// Implements Requirement 11.2 - Call preview endpoint.
func (m PreviewModel) generatePreview() tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return PreviewErrorMsg{Error: &api.CLIError{
				Code:    api.ErrConnection,
				Message: "API client not initialized",
			}}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		// Call the preview API
		// Note: The preview endpoint may not exist yet in the API client.
		// For now, we'll simulate a preview response or return an error.
		result, err := m.callPreviewAPI(ctx)
		if err != nil {
			return PreviewErrorMsg{Error: err}
		}
		return PreviewCompleteMsg{
			FlakeContent: result.FlakeContent,
			Warnings:     result.Warnings,
		}
	}
}

// callPreviewAPI makes the actual API call for preview.
// This is a placeholder that will be updated when the API endpoint is available.
func (m PreviewModel) callPreviewAPI(ctx context.Context) (*PreviewResponse, error) {
	// The preview API endpoint is not yet implemented in the control-plane.
	// Return an error indicating this feature is not yet available.
	return nil, &api.CLIError{
		Code:    api.ErrUnknown,
		Message: "Preview feature not yet available",
		Details: "The preview API endpoint is not yet implemented",
		Hint:    "This feature will be available in a future release",
	}
}

// Update handles messages for the preview model.
func (m PreviewModel) Update(msg tea.Msg) (PreviewModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case spinner.TickMsg:
		if m.loading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}

	case PreviewCompleteMsg:
		m.loading = false
		m.flakeContent = msg.FlakeContent
		m.warnings = msg.Warnings
		m.viewport.SetContent(m.flakeContent)
		return m, nil

	case PreviewErrorMsg:
		m.loading = false
		m.err = msg.Error
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// Reserve space for title, warnings, and help
		headerHeight := 4
		footerHeight := 3
		warningHeight := 0
		if len(m.warnings) > 0 {
			warningHeight = len(m.warnings) + 2
		}
		viewportHeight := msg.Height - headerHeight - footerHeight - warningHeight
		if viewportHeight < 5 {
			viewportHeight = 5
		}
		viewportWidth := msg.Width - 6 // Account for container padding and border
		if viewportWidth < 40 {
			viewportWidth = 40
		}
		m.viewport.Width = viewportWidth
		m.viewport.Height = viewportHeight
		if m.flakeContent != "" {
			m.viewport.SetContent(m.flakeContent)
		}
		return m, nil

	case tea.KeyMsg:
		if m.loading {
			// Only allow escape during loading
			if msg.String() == "esc" {
				m.cancelled = true
				return m, func() tea.Msg {
					return PreviewCancelledMsg{}
				}
			}
			return m, nil
		}

		switch msg.String() {
		case "a", "A":
			// Accept preview
			if m.flakeContent != "" {
				m.accepted = true
				return m, func() tea.Msg {
					return PreviewAcceptedMsg{FlakeContent: m.flakeContent}
				}
			}

		case "e", "E":
			// Edit configuration
			return m, func() tea.Msg {
				return PreviewEditMsg{}
			}

		case "esc":
			// Cancel
			m.cancelled = true
			return m, func() tea.Msg {
				return PreviewCancelledMsg{}
			}

		// Viewport navigation
		case "j", "down":
			m.viewport.LineDown(1)
			return m, nil

		case "k", "up":
			m.viewport.LineUp(1)
			return m, nil

		case "g":
			m.viewport.GotoTop()
			return m, nil

		case "G":
			m.viewport.GotoBottom()
			return m, nil

		case "ctrl+d":
			m.viewport.HalfViewDown()
			return m, nil

		case "ctrl+u":
			m.viewport.HalfViewUp()
			return m, nil
		}
	}

	// Update viewport
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}


// View renders the preview.
// Implements Requirement 11.3 - Display flake content in scrollable viewport.
func (m PreviewModel) View() string {
	var b strings.Builder

	// Title
	b.WriteString(m.titleStyle.Render("Generated Flake Preview"))
	b.WriteString("\n\n")

	// Loading state
	if m.loading {
		b.WriteString(m.spinner.View())
		b.WriteString(" Generating flake preview...")
		b.WriteString("\n\n")
		b.WriteString(m.helpStyle.Render("esc cancel"))
		return m.containerStyle.Render(b.String())
	}

	// Error state
	if m.err != nil {
		b.WriteString(m.errorStyle.Render("✗ Preview Generation Failed"))
		b.WriteString("\n\n")
		b.WriteString(m.errorStyle.Render(m.err.Error()))
		b.WriteString("\n\n")
		b.WriteString(m.helpStyle.Render("[E] Edit Config • esc cancel"))
		return m.containerStyle.Render(b.String())
	}

	// No content
	if m.flakeContent == "" {
		b.WriteString("No preview content available")
		b.WriteString("\n\n")
		b.WriteString(m.helpStyle.Render("[E] Edit Config • esc cancel"))
		return m.containerStyle.Render(b.String())
	}

	// Warnings section (Requirement 11.6 - highlight warnings in preview)
	if len(m.warnings) > 0 {
		b.WriteString(m.warningStyle.Render("⚠ Warnings"))
		b.WriteString("\n")
		for _, warning := range m.warnings {
			b.WriteString("  • ")
			b.WriteString(m.warningStyle.Render(warning))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	// Flake content in viewport
	b.WriteString(m.codeStyle.Render("─── flake.nix ───"))
	b.WriteString("\n")
	b.WriteString(m.viewport.View())
	b.WriteString("\n")

	// Scroll indicator
	scrollPercent := m.viewport.ScrollPercent() * 100
	if scrollPercent > 0 && scrollPercent < 100 {
		b.WriteString(m.helpStyle.Render(strings.Repeat("─", 20)))
		b.WriteString("\n")
	}

	// Help
	b.WriteString("\n")
	b.WriteString(m.helpStyle.Render("[A] Accept • [E] Edit Config • ↑/k up • ↓/j down • g top • G bottom • esc cancel"))

	return m.containerStyle.Render(b.String())
}

// IsLoading returns true if preview generation is in progress.
func (m PreviewModel) IsLoading() bool {
	return m.loading
}

// IsAccepted returns true if preview was accepted.
func (m PreviewModel) IsAccepted() bool {
	return m.accepted
}

// IsCancelled returns true if preview was cancelled.
func (m PreviewModel) IsCancelled() bool {
	return m.cancelled
}

// GetFlakeContent returns the flake content.
func (m PreviewModel) GetFlakeContent() string {
	return m.flakeContent
}

// GetWarnings returns the warnings.
func (m PreviewModel) GetWarnings() []string {
	return m.warnings
}

// GetError returns any error that occurred.
func (m PreviewModel) GetError() error {
	return m.err
}

// SetFlakeContent sets the flake content (for testing or pre-population).
func (m *PreviewModel) SetFlakeContent(content string) {
	m.flakeContent = content
	m.loading = false
	m.err = nil
	m.viewport.SetContent(content)
}

// SetWarnings sets the warnings (for testing or pre-population).
func (m *PreviewModel) SetWarnings(warnings []string) {
	m.warnings = warnings
}

// SetError sets an error (for testing).
func (m *PreviewModel) SetError(err error) {
	m.err = err
	m.loading = false
}

// SetLoading sets the loading state (for testing).
func (m *PreviewModel) SetLoading(loading bool) {
	m.loading = loading
}

// GetViewportContent returns the content currently in the viewport.
// This is useful for testing to verify the content is displayed correctly.
func (m PreviewModel) GetViewportContent() string {
	return m.viewport.View()
}

// SetDimensions sets the width and height of the preview model.
func (m *PreviewModel) SetDimensions(width, height int) {
	m.width = width
	m.height = height
	// Update viewport dimensions
	headerHeight := 4
	footerHeight := 3
	warningHeight := 0
	if len(m.warnings) > 0 {
		warningHeight = len(m.warnings) + 2
	}
	viewportHeight := height - headerHeight - footerHeight - warningHeight
	if viewportHeight < 5 {
		viewportHeight = 5
	}
	viewportWidth := width - 6
	if viewportWidth < 40 {
		viewportWidth = 40
	}
	m.viewport.Width = viewportWidth
	m.viewport.Height = viewportHeight
	if m.flakeContent != "" {
		m.viewport.SetContent(m.flakeContent)
	}
}
