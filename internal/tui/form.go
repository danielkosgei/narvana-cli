// Package tui provides the interactive terminal user interface.
package tui

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// FormField represents a single input field in a form.
type FormField struct {
	Label       string
	Placeholder string
	Value       string
	Validator   func(string) error
	Required    bool
	input       textinput.Model
}

// FormModel represents a form with multiple input fields.
type FormModel struct {
	Title     string
	Fields    []FormField
	focused   int
	err       error
	submitted bool
	cancelled bool

	// Styles
	titleStyle       lipgloss.Style
	labelStyle       lipgloss.Style
	inputStyle       lipgloss.Style
	focusedStyle     lipgloss.Style
	errorStyle       lipgloss.Style
	helpStyle        lipgloss.Style
	containerStyle   lipgloss.Style
}

// FormSubmittedMsg is sent when the form is submitted.
type FormSubmittedMsg struct {
	Values map[string]string
}

// FormCancelledMsg is sent when the form is cancelled.
type FormCancelledMsg struct{}

// NewFormModel creates a new form model with the given title and fields.
func NewFormModel(title string, fields []FormField) FormModel {
	// Initialize text inputs for each field
	for i := range fields {
		ti := textinput.New()
		ti.Placeholder = fields[i].Placeholder
		ti.SetValue(fields[i].Value)
		if i == 0 {
			ti.Focus()
		}
		fields[i].input = ti
	}

	return FormModel{
		Title:     title,
		Fields:    fields,
		focused:   0,
		submitted: false,
		cancelled: false,

		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1),
		labelStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			Width(15),
		inputStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")),
		focusedStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("205")).
			Bold(true),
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
	}
}


// Init initializes the form model.
func (m FormModel) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles messages for the form model.
func (m FormModel) Update(msg tea.Msg) (FormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			// Move to next field
			m.Fields[m.focused].input.Blur()
			m.focused = (m.focused + 1) % len(m.Fields)
			m.Fields[m.focused].input.Focus()
			return m, nil

		case "shift+tab", "up":
			// Move to previous field
			m.Fields[m.focused].input.Blur()
			m.focused = (m.focused - 1 + len(m.Fields)) % len(m.Fields)
			m.Fields[m.focused].input.Focus()
			return m, nil

		case "enter":
			// Validate and submit
			if err := m.Validate(); err != nil {
				m.err = err
				return m, nil
			}
			m.submitted = true
			return m, func() tea.Msg {
				return FormSubmittedMsg{Values: m.Values()}
			}

		case "esc":
			// Cancel the form
			m.cancelled = true
			return m, func() tea.Msg {
				return FormCancelledMsg{}
			}
		}
	}

	// Update the focused input
	var cmd tea.Cmd
	m.Fields[m.focused].input, cmd = m.Fields[m.focused].input.Update(msg)
	// Clear error when user types
	m.err = nil
	return m, cmd
}

// View renders the form.
func (m FormModel) View() string {
	var b strings.Builder

	// Title
	b.WriteString(m.titleStyle.Render(m.Title))
	b.WriteString("\n\n")

	// Fields
	for i, field := range m.Fields {
		label := field.Label
		if field.Required {
			label += " *"
		}

		if i == m.focused {
			b.WriteString(m.focusedStyle.Render(m.labelStyle.Render(label)))
		} else {
			b.WriteString(m.labelStyle.Render(label))
		}
		b.WriteString(": ")
		b.WriteString(field.input.View())
		b.WriteString("\n")
	}

	// Error message
	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(m.errorStyle.Render("Error: " + m.err.Error()))
	}

	// Help
	b.WriteString("\n")
	b.WriteString(m.helpStyle.Render("tab/↓ next • shift+tab/↑ prev • enter submit • esc cancel"))

	return m.containerStyle.Render(b.String())
}

// Values returns the current values of all fields as a map.
func (m FormModel) Values() map[string]string {
	values := make(map[string]string)
	for _, field := range m.Fields {
		values[field.Label] = field.input.Value()
	}
	return values
}

// Validate validates all fields and returns the first error encountered.
func (m FormModel) Validate() error {
	for _, field := range m.Fields {
		value := field.input.Value()

		// Check required fields
		if field.Required && strings.TrimSpace(value) == "" {
			return &FormValidationError{
				Field:   field.Label,
				Message: "is required",
			}
		}

		// Run custom validator if present
		if field.Validator != nil && value != "" {
			if err := field.Validator(value); err != nil {
				return err
			}
		}
	}
	return nil
}

// IsSubmitted returns true if the form was submitted.
func (m FormModel) IsSubmitted() bool {
	return m.submitted
}

// IsCancelled returns true if the form was cancelled.
func (m FormModel) IsCancelled() bool {
	return m.cancelled
}

// GetFocused returns the index of the currently focused field.
func (m FormModel) GetFocused() int {
	return m.focused
}

// SetFocused sets the focused field index.
func (m *FormModel) SetFocused(idx int) {
	if idx >= 0 && idx < len(m.Fields) {
		m.Fields[m.focused].input.Blur()
		m.focused = idx
		m.Fields[m.focused].input.Focus()
	}
}

// FormValidationError represents a validation error for a form field.
type FormValidationError struct {
	Field   string
	Message string
}

func (e *FormValidationError) Error() string {
	return e.Field + " " + e.Message
}

// ValidateAppName validates an application name.
// App names must be lowercase alphanumeric with hyphens, starting with a letter.
func ValidateAppName(name string) error {
	if len(name) < 2 || len(name) > 63 {
		return &FormValidationError{
			Field:   "Name",
			Message: "must be between 2 and 63 characters",
		}
	}

	pattern := regexp.MustCompile(`^[a-z][a-z0-9-]*[a-z0-9]$`)
	if !pattern.MatchString(name) {
		return &FormValidationError{
			Field:   "Name",
			Message: "must be lowercase alphanumeric with hyphens, starting with a letter",
		}
	}

	// Check for consecutive hyphens
	if strings.Contains(name, "--") {
		return &FormValidationError{
			Field:   "Name",
			Message: "cannot contain consecutive hyphens",
		}
	}

	return nil
}

// ValidateGitURL validates a git repository URL.
func ValidateGitURL(url string) error {
	if url == "" {
		return nil // Optional field
	}

	// Basic URL validation
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "git@") {
		return &FormValidationError{
			Field:   "Git Repo",
			Message: "must be a valid git URL (https:// or git@)",
		}
	}

	return nil
}


// NewCreateAppForm creates a form for creating a new application.
// Note: Git repo is no longer required at app level - services are added separately.
func NewCreateAppForm() FormModel {
	return NewFormModel("Create Application", []FormField{
		{
			Label:       "Name",
			Placeholder: "my-app",
			Required:    true,
			Validator:   ValidateAppName,
		},
	})
}

// NewDeployForm creates a form for deploying an application.
func NewDeployForm(appName string) FormModel {
	return NewFormModel("Deploy "+appName, []FormField{
		{
			Label:       "Build Type",
			Placeholder: "oci or pure-nix",
			Value:       "oci",
			Required:    true,
			Validator: func(s string) error {
				if s != "oci" && s != "pure-nix" {
					return &FormValidationError{
						Field:   "Build Type",
						Message: "must be 'oci' or 'pure-nix'",
					}
				}
				return nil
			},
		},
	})
}

// NewScaleServiceForm creates a form for scaling a service.
func NewScaleServiceForm(serviceName string, currentReplicas int) FormModel {
	return NewFormModel("Scale "+serviceName, []FormField{
		{
			Label:       "Replicas",
			Placeholder: "number of replicas",
			Value:       fmt.Sprintf("%d", currentReplicas),
			Required:    true,
			Validator:   ValidateReplicaCount,
		},
	})
}

// ValidateReplicaCount validates a replica count input.
// Replica count must be a positive integer.
func ValidateReplicaCount(value string) error {
	if value == "" {
		return &FormValidationError{
			Field:   "Replicas",
			Message: "is required",
		}
	}

	// Try to parse as integer
	var replicas int
	_, err := fmt.Sscanf(value, "%d", &replicas)
	if err != nil {
		return &FormValidationError{
			Field:   "Replicas",
			Message: "must be a valid number",
		}
	}

	if replicas < 0 {
		return &FormValidationError{
			Field:   "Replicas",
			Message: "must be a non-negative integer",
		}
	}

	return nil
}

// NewAddSecretForm creates a form for adding a new secret.
func NewAddSecretForm(appName string) FormModel {
	return NewFormModel("Add Secret - "+appName, []FormField{
		{
			Label:       "Key",
			Placeholder: "SECRET_KEY",
			Required:    true,
			Validator:   ValidateSecretKey,
		},
		{
			Label:       "Value",
			Placeholder: "secret value",
			Required:    true,
		},
	})
}

// ValidateSecretKey validates a secret key.
// Secret keys must be uppercase alphanumeric with underscores, starting with a letter.
func ValidateSecretKey(key string) error {
	if len(key) < 1 || len(key) > 256 {
		return &FormValidationError{
			Field:   "Key",
			Message: "must be between 1 and 256 characters",
		}
	}

	// Check for valid characters (uppercase letters, numbers, underscores)
	for i, c := range key {
		if i == 0 {
			// First character must be a letter
			if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')) {
				return &FormValidationError{
					Field:   "Key",
					Message: "must start with a letter",
				}
			}
		} else {
			// Subsequent characters can be letters, numbers, or underscores
			if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_') {
				return &FormValidationError{
					Field:   "Key",
					Message: "must contain only letters, numbers, and underscores",
				}
			}
		}
	}

	return nil
}

// ValidateServiceName validates a service name.
// Service names must be lowercase alphanumeric with hyphens, starting with a letter.
func ValidateServiceName(name string) error {
	if len(name) < 2 || len(name) > 63 {
		return &FormValidationError{
			Field:   "Name",
			Message: "must be between 2 and 63 characters",
		}
	}

	pattern := regexp.MustCompile(`^[a-z][a-z0-9-]*[a-z0-9]$`)
	if !pattern.MatchString(name) {
		return &FormValidationError{
			Field:   "Name",
			Message: "must be lowercase alphanumeric with hyphens, starting with a letter",
		}
	}

	// Check for consecutive hyphens
	if strings.Contains(name, "--") {
		return &FormValidationError{
			Field:   "Name",
			Message: "cannot contain consecutive hyphens",
		}
	}

	return nil
}

// ValidateGitRepoURL validates a git repository URL for service source.
func ValidateGitRepoURL(url string) error {
	if url == "" {
		return nil // Optional field - will be validated with other source fields
	}

	// Accept: github.com/owner/repo, gitlab.com/owner/repo, https://..., git@...
	validPatterns := []string{
		`^github\.com/[\w.-]+/[\w.-]+`,
		`^gitlab\.com/[\w.-]+/[\w.-]+`,
		`^https?://[\w.-]+/[\w.-]+/[\w.-]+`,
		`^git@[\w.-]+:[\w.-]+/[\w.-]+`,
	}
	for _, pattern := range validPatterns {
		if matched, _ := regexp.MatchString(pattern, url); matched {
			return nil
		}
	}
	return &FormValidationError{
		Field:   "Git Repo",
		Message: "must be a valid git repository URL (e.g., github.com/owner/repo)",
	}
}

// ValidateFlakeURI validates a Nix flake URI.
func ValidateFlakeURI(uri string) error {
	if uri == "" {
		return nil // Optional field - will be validated with other source fields
	}

	// Accept: github:owner/repo, gitlab:owner/repo, nixpkgs#pkg, path:/local
	validPatterns := []string{
		`^github:[\w.-]+/[\w.-]+`,
		`^gitlab:[\w.-]+/[\w.-]+`,
		`^nixpkgs#[\w.-]+`,
		`^path:/`,
		`^git\+https?://`,
	}
	for _, pattern := range validPatterns {
		if matched, _ := regexp.MatchString(pattern, uri); matched {
			return nil
		}
	}
	return &FormValidationError{
		Field:   "Flake URI",
		Message: "must be a valid flake URI (e.g., github:owner/repo#output)",
	}
}

// ValidateImageRef validates an OCI image reference.
func ValidateImageRef(ref string) error {
	if ref == "" {
		return nil // Optional field - will be validated with other source fields
	}

	// Accept: registry/image:tag, image:tag, image@sha256:...
	validPattern := `^[\w.-]+(\.[\w.-]+)*(:\d+)?(/[\w.-]+)*(:[a-zA-Z0-9._-]+)?(@sha256:[a-f0-9]+)?$`
	if matched, _ := regexp.MatchString(validPattern, ref); matched {
		return nil
	}
	return &FormValidationError{
		Field:   "Image",
		Message: "must be a valid OCI image reference (e.g., docker.io/postgres:16)",
	}
}

// NewAddServiceForm creates a form for adding a new service.
// The form supports three source types: git, flake, or image.
// Only one source type should be provided.
func NewAddServiceForm(appName string) FormModel {
	return NewFormModel("Add Service - "+appName, []FormField{
		{
			Label:       "Name",
			Placeholder: "my-service",
			Required:    true,
			Validator:   ValidateServiceName,
		},
		{
			Label:       "Git Repo",
			Placeholder: "github.com/owner/repo",
			Required:    false,
			Validator:   ValidateGitRepoURL,
		},
		{
			Label:       "Git Ref",
			Placeholder: "main (default)",
			Required:    false,
		},
		{
			Label:       "Flake Output",
			Placeholder: "packages.x86_64-linux.default",
			Required:    false,
		},
		{
			Label:       "Flake URI",
			Placeholder: "github:owner/repo#output",
			Required:    false,
			Validator:   ValidateFlakeURI,
		},
		{
			Label:       "Image",
			Placeholder: "docker.io/postgres:16",
			Required:    false,
			Validator:   ValidateImageRef,
		},
	})
}

// NewDeployServiceForm creates a form for deploying a specific service.
func NewDeployServiceForm(appName, serviceName string) FormModel {
	return NewFormModel("Deploy "+serviceName+" ("+appName+")", []FormField{
		{
			Label:       "Git Ref",
			Placeholder: "main (leave empty for default)",
			Required:    false,
		},
	})
}
