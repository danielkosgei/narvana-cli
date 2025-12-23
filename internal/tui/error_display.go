// Package tui provides the interactive terminal user interface.
package tui

import (
	"net/http"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/narvanalabs/narvana-cli/internal/api"
)

// ErrorDisplayModel displays error messages with suggestions and retry options.
// Implements Requirements 7.3, 15.2 - Display actionable error messages and offer retry for 5xx errors.
type ErrorDisplayModel struct {
	err         error
	message     string
	code        string
	suggestions []string
	canRetry    bool
	visible     bool

	// OCI fallback notification (Requirement 7.4)
	ociFallback        bool
	ociFallbackMessage string

	// Selected action
	selectedAction int
	actions        []ErrorAction

	// Styles
	titleStyle       lipgloss.Style
	messageStyle     lipgloss.Style
	codeStyle        lipgloss.Style
	suggestionStyle  lipgloss.Style
	actionStyle      lipgloss.Style
	selectedStyle    lipgloss.Style
	helpStyle        lipgloss.Style
	containerStyle   lipgloss.Style
	warningStyle     lipgloss.Style
	ociFallbackStyle lipgloss.Style
}

// ErrorAction represents an action that can be taken in response to an error.
type ErrorAction struct {
	Label string
	Key   string
	Value string
}

// ErrorActionMsg is sent when the user selects an error action.
type ErrorActionMsg struct {
	Action string
}

// OCIFallbackMsg is sent when an OCI fallback occurs during build.
// Implements Requirement 7.4 - Notify when build type changed to OCI.
type OCIFallbackMsg struct {
	OriginalBuildType string
	NewBuildType      string
	Reason            string
}

// NewOCIFallbackMsg creates a new OCI fallback message.
func NewOCIFallbackMsg(originalType, reason string) OCIFallbackMsg {
	return OCIFallbackMsg{
		OriginalBuildType: originalType,
		NewBuildType:      "oci",
		Reason:            reason,
	}
}

// NewErrorDisplay creates a new error display from an error.
func NewErrorDisplay(err error) ErrorDisplayModel {
	m := ErrorDisplayModel{
		err:            err,
		visible:        true,
		selectedAction: 0,
		actions:        []ErrorAction{},

		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("196")). // Red
			MarginBottom(1),
		messageStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")),
		codeStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Italic(true),
		suggestionStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")). // Orange
			PaddingLeft(2),
		actionStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			PaddingLeft(4),
		selectedStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("205")).
			Bold(true).
			PaddingLeft(2),
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1),
		containerStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("196")).
			Padding(1, 2),
		warningStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")),
		ociFallbackStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			Bold(true).
			MarginTop(1),
	}

	// Parse the error to extract message and determine retry capability
	m.parseError(err)

	return m
}

// parseError extracts information from the error and sets up the model.
func (m *ErrorDisplayModel) parseError(err error) {
	if err == nil {
		return
	}

	m.message = err.Error()

	// Check if it's a CLIError with structured information
	if cliErr, ok := err.(*api.CLIError); ok {
		m.message = cliErr.Message
		if cliErr.Details != "" {
			m.message = cliErr.Message + ": " + cliErr.Details
		}

		// Set error code
		m.code = m.getErrorCodeString(cliErr.Code)

		// Add hint as suggestion if available
		if cliErr.Hint != "" {
			m.suggestions = append(m.suggestions, cliErr.Hint)
		}

		// Determine if retry is available based on error code
		// Property 15: Error Retry Availability - 5xx errors should offer retry
		m.canRetry = IsRetryableError(cliErr)
	}

	// Set up actions based on retry capability
	m.updateActions()
}

// getErrorCodeString converts an error code to a string representation.
func (m *ErrorDisplayModel) getErrorCodeString(code api.ErrorCode) string {
	switch code {
	case api.ErrConnection:
		return "CONNECTION_ERROR"
	case api.ErrAuthentication:
		return "AUTH_ERROR"
	case api.ErrNotFound:
		return "NOT_FOUND"
	case api.ErrValidation:
		return "VALIDATION_ERROR"
	case api.ErrRateLimit:
		return "RATE_LIMIT"
	case api.ErrConflict:
		return "CONFLICT"
	case api.ErrInternal:
		return "INTERNAL_ERROR"
	default:
		return "UNKNOWN_ERROR"
	}
}

// updateActions updates the available actions based on current state.
func (m *ErrorDisplayModel) updateActions() {
	m.actions = []ErrorAction{}

	if m.canRetry {
		m.actions = append(m.actions, ErrorAction{
			Label: "Retry",
			Key:   "R",
			Value: "retry",
		})
	}

	if m.ociFallback {
		m.actions = append(m.actions, ErrorAction{
			Label: "Retry as OCI",
			Key:   "O",
			Value: "retry_oci",
		})
	}

	m.actions = append(m.actions, ErrorAction{
		Label: "View Logs",
		Key:   "V",
		Value: "view_logs",
	})

	m.actions = append(m.actions, ErrorAction{
		Label: "Dismiss",
		Key:   "Esc",
		Value: "dismiss",
	})
}

// IsRetryableError determines if an error should offer a retry option.
// Property 15: Error Retry Availability - 5xx errors (ErrInternal) should offer retry.
func IsRetryableError(err error) bool {
	if err == nil {
		return false
	}

	if cliErr, ok := err.(*api.CLIError); ok {
		// 5xx errors (internal server errors) should be retryable
		return cliErr.Code == api.ErrInternal
	}

	return false
}

// IsRetryableHTTPStatus determines if an HTTP status code should offer retry.
// Property 15: Error Retry Availability - 5xx status codes should offer retry.
func IsRetryableHTTPStatus(statusCode int) bool {
	return statusCode >= http.StatusInternalServerError && statusCode < 600
}

// AddSuggestion adds a suggestion to the error display.
func (m ErrorDisplayModel) AddSuggestion(suggestion string) ErrorDisplayModel {
	m.suggestions = append(m.suggestions, suggestion)
	return m
}

// SetRetryable marks the error as retryable.
func (m ErrorDisplayModel) SetRetryable(canRetry bool) ErrorDisplayModel {
	m.canRetry = canRetry
	m.updateActions()
	return m
}

// SetOCIFallback sets the OCI fallback notification.
// Implements Requirement 7.4 - Notify when build type changed to OCI.
func (m ErrorDisplayModel) SetOCIFallback(enabled bool, message string) ErrorDisplayModel {
	m.ociFallback = enabled
	m.ociFallbackMessage = message
	m.updateActions()
	return m
}

// SetCode sets the error code.
func (m ErrorDisplayModel) SetCode(code string) ErrorDisplayModel {
	m.code = code
	return m
}

// SetMessage sets the error message.
func (m ErrorDisplayModel) SetMessage(message string) ErrorDisplayModel {
	m.message = message
	return m
}

// Show makes the error display visible.
func (m ErrorDisplayModel) Show() ErrorDisplayModel {
	m.visible = true
	return m
}

// Hide hides the error display.
func (m ErrorDisplayModel) Hide() ErrorDisplayModel {
	m.visible = false
	return m
}

// IsVisible returns true if the error display is visible.
func (m ErrorDisplayModel) IsVisible() bool {
	return m.visible
}

// GetError returns the underlying error.
func (m ErrorDisplayModel) GetError() error {
	return m.err
}

// GetMessage returns the error message.
func (m ErrorDisplayModel) GetMessage() string {
	return m.message
}

// GetCode returns the error code.
func (m ErrorDisplayModel) GetCode() string {
	return m.code
}

// GetSuggestions returns the suggestions.
func (m ErrorDisplayModel) GetSuggestions() []string {
	return m.suggestions
}

// CanRetry returns true if the error is retryable.
func (m ErrorDisplayModel) CanRetry() bool {
	return m.canRetry
}

// HasOCIFallback returns true if OCI fallback is available.
func (m ErrorDisplayModel) HasOCIFallback() bool {
	return m.ociFallback
}

// GetOCIFallbackMessage returns the OCI fallback message.
func (m ErrorDisplayModel) GetOCIFallbackMessage() string {
	return m.ociFallbackMessage
}

// GetActions returns the available actions.
func (m ErrorDisplayModel) GetActions() []ErrorAction {
	return m.actions
}

// GetSelectedAction returns the currently selected action index.
func (m ErrorDisplayModel) GetSelectedAction() int {
	return m.selectedAction
}

// Init initializes the error display model.
func (m ErrorDisplayModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the error display model.
func (m ErrorDisplayModel) Update(msg tea.Msg) (ErrorDisplayModel, tea.Cmd) {
	if !m.visible {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.selectedAction > 0 {
				m.selectedAction--
			}
			return m, nil

		case "down", "j":
			if m.selectedAction < len(m.actions)-1 {
				m.selectedAction++
			}
			return m, nil

		case "enter":
			if len(m.actions) > 0 {
				action := m.actions[m.selectedAction].Value
				m.visible = false
				return m, func() tea.Msg {
					return ErrorActionMsg{Action: action}
				}
			}
			return m, nil

		case "r", "R":
			if m.canRetry {
				m.visible = false
				return m, func() tea.Msg {
					return ErrorActionMsg{Action: "retry"}
				}
			}
			return m, nil

		case "o", "O":
			if m.ociFallback {
				m.visible = false
				return m, func() tea.Msg {
					return ErrorActionMsg{Action: "retry_oci"}
				}
			}
			return m, nil

		case "v", "V":
			m.visible = false
			return m, func() tea.Msg {
				return ErrorActionMsg{Action: "view_logs"}
			}

		case "esc":
			m.visible = false
			return m, func() tea.Msg {
				return ErrorActionMsg{Action: "dismiss"}
			}
		}
	}

	return m, nil
}

// View renders the error display.
func (m ErrorDisplayModel) View() string {
	if !m.visible {
		return ""
	}

	var b strings.Builder

	// Title
	b.WriteString(m.titleStyle.Render("❌ Error"))
	b.WriteString("\n\n")

	// Error message
	b.WriteString(m.messageStyle.Render(m.message))
	b.WriteString("\n")

	// Error code
	if m.code != "" {
		b.WriteString(m.codeStyle.Render("Code: " + m.code))
		b.WriteString("\n")
	}

	// OCI fallback notification (Requirement 7.4)
	if m.ociFallback && m.ociFallbackMessage != "" {
		b.WriteString("\n")
		b.WriteString(m.ociFallbackStyle.Render("⚠️ " + m.ociFallbackMessage))
		b.WriteString("\n")
	}

	// Suggestions (Requirement 7.3 - actionable error messages)
	if len(m.suggestions) > 0 {
		b.WriteString("\n")
		b.WriteString(m.warningStyle.Render("Suggestions:"))
		b.WriteString("\n")
		for i, suggestion := range m.suggestions {
			b.WriteString(m.suggestionStyle.Render(
				strings.Repeat(" ", 2) + itoa(i+1) + ". " + suggestion,
			))
			b.WriteString("\n")
		}
	}

	// Actions
	if len(m.actions) > 0 {
		b.WriteString("\n")
		for i, action := range m.actions {
			if i == m.selectedAction {
				b.WriteString(m.selectedStyle.Render("❯ [" + action.Key + "] " + action.Label))
			} else {
				b.WriteString(m.actionStyle.Render("  [" + action.Key + "] " + action.Label))
			}
			b.WriteString("\n")
		}
	}

	// Help text
	b.WriteString("\n")
	b.WriteString(m.helpStyle.Render("[↑/↓] Navigate  [Enter] Select"))

	return m.containerStyle.Render(b.String())
}

// itoa converts an integer to a string (simple helper to avoid strconv import).
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	if i < 0 {
		return "-" + itoa(-i)
	}
	var digits []byte
	for i > 0 {
		digits = append([]byte{byte('0' + i%10)}, digits...)
		i /= 10
	}
	return string(digits)
}

// NewBuildErrorDisplay creates an error display for build failures.
// Implements Requirement 7.3 - Display actionable error messages with suggestions.
func NewBuildErrorDisplay(err error, buildStrategy string) ErrorDisplayModel {
	m := NewErrorDisplay(err)
	m.code = "BUILD_ERROR"

	// Add build-specific suggestions based on the error
	if strings.Contains(m.message, "vendor hash") || strings.Contains(m.message, "hash mismatch") {
		m.suggestions = append(m.suggestions,
			"Check go.mod syntax",
			"Verify network connectivity",
			"Try building locally first",
			"Switch to OCI build type",
		)
		m.ociFallback = true
		m.ociFallbackMessage = "Pure Nix build failed. You can retry with OCI build type."
	} else if strings.Contains(m.message, "flake") {
		m.suggestions = append(m.suggestions,
			"Verify flake.nix exists in repository",
			"Check flake syntax with 'nix flake check'",
			"Ensure flake output path is correct",
		)
	} else if strings.Contains(m.message, "timeout") {
		m.suggestions = append(m.suggestions,
			"Increase build timeout in configuration",
			"Check for large dependencies",
			"Consider using OCI build for faster builds",
		)
		m.canRetry = true
	} else {
		// Generic build error suggestions
		m.suggestions = append(m.suggestions,
			"Check the build logs for more details",
			"Verify your repository configuration",
			"Try running the build locally first",
		)
	}

	m.updateActions()
	return m
}

// NewDetectionErrorDisplay creates an error display for detection failures.
func NewDetectionErrorDisplay(err error) ErrorDisplayModel {
	m := NewErrorDisplay(err)
	m.code = "DETECTION_ERROR"

	m.suggestions = append(m.suggestions,
		"Verify the repository URL is correct",
		"Ensure the repository is accessible",
		"Try selecting a build strategy manually",
	)

	m.updateActions()
	return m
}

// NewNetworkErrorDisplay creates an error display for network failures.
// Implements Requirement 15.2 - Offer retry for 5xx errors.
func NewNetworkErrorDisplay(err error) ErrorDisplayModel {
	m := NewErrorDisplay(err)
	m.code = "NETWORK_ERROR"
	m.canRetry = true

	m.suggestions = append(m.suggestions,
		"Check your network connection",
		"Verify the API URL is correct",
		"Try again in a few moments",
	)

	m.updateActions()
	return m
}

// HandleAPIError processes API errors and returns an appropriate ErrorDisplayModel.
// This is a helper function for common error handling patterns.
func HandleAPIError(err error) ErrorDisplayModel {
	if err == nil {
		return ErrorDisplayModel{}
	}

	if cliErr, ok := err.(*api.CLIError); ok {
		switch cliErr.Code {
		case api.ErrConnection:
			return NewNetworkErrorDisplay(err)
		case api.ErrInternal:
			m := NewErrorDisplay(err)
			m.canRetry = true
			m.suggestions = append(m.suggestions, "This is a server error. Please try again.")
			m.updateActions()
			return m
		case api.ErrValidation:
			m := NewErrorDisplay(err)
			m.suggestions = append(m.suggestions, "Check your input and try again.")
			return m
		case api.ErrRateLimit:
			m := NewErrorDisplay(err)
			m.suggestions = append(m.suggestions, "You've been rate limited. Please wait and try again.")
			return m
		default:
			return NewErrorDisplay(err)
		}
	}

	return NewErrorDisplay(err)
}


// NewOCIFallbackErrorDisplay creates an error display for OCI fallback scenarios.
// Implements Requirement 7.4 - Notify when build type changed to OCI.
func NewOCIFallbackErrorDisplay(originalBuildType, reason string) ErrorDisplayModel {
	m := ErrorDisplayModel{
		visible:        true,
		selectedAction: 0,
		ociFallback:    true,
		ociFallbackMessage: "Build type automatically changed from " + originalBuildType + " to OCI",

		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("214")). // Orange/warning color
			MarginBottom(1),
		messageStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")),
		codeStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Italic(true),
		suggestionStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			PaddingLeft(2),
		actionStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			PaddingLeft(4),
		selectedStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("205")).
			Bold(true).
			PaddingLeft(2),
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1),
		containerStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("214")).
			Padding(1, 2),
		warningStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")),
		ociFallbackStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			Bold(true).
			MarginTop(1),
	}

	m.message = reason
	m.code = "OCI_FALLBACK"

	m.suggestions = append(m.suggestions,
		"The build will continue using OCI container format",
		"OCI builds may have different performance characteristics",
		"You can configure auto_retry_as_oci in build config to control this behavior",
	)

	m.actions = []ErrorAction{
		{Label: "Continue", Key: "Enter", Value: "continue"},
		{Label: "View Details", Key: "V", Value: "view_details"},
		{Label: "Cancel Build", Key: "Esc", Value: "cancel"},
	}

	return m
}

// ViewOCIFallbackNotification renders a simple OCI fallback notification banner.
// This can be used inline in other views to show the fallback occurred.
func ViewOCIFallbackNotification(originalType, newType string) string {
	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color("214")).
		Bold(true).
		Padding(0, 1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("214"))

	return style.Render("⚠️ Build type changed: " + originalType + " → " + newType)
}
