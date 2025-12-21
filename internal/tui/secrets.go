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

// SecretsModel represents the secrets management view.
type SecretsModel struct {
	appName   string
	secrets   []api.Secret
	cursor    int
	loading   bool
	err       error
	width     int
	height    int
	apiClient api.Client
	spinner   spinner.Model

	// Styles
	titleStyle    lipgloss.Style
	labelStyle    lipgloss.Style
	valueStyle    lipgloss.Style
	headerStyle   lipgloss.Style
	selectedStyle lipgloss.Style
	normalStyle   lipgloss.Style
	helpStyle     lipgloss.Style
	errorStyle    lipgloss.Style
	hiddenStyle   lipgloss.Style
}

// secretsLoadedMsg is sent when secrets are loaded from the API.
type secretsLoadedMsg struct {
	secrets []api.Secret
	err     error
}

// openSecretsViewMsg signals navigation to secrets view.
type openSecretsViewMsg struct {
	appName string
}

// backFromSecretsMsg signals navigation back from secrets view.
type backFromSecretsMsg struct{}

// openAddSecretFormMsg signals to open the add secret form.
type openAddSecretFormMsg struct {
	appName string
}

// openDeleteSecretDialogMsg signals to open the delete secret confirmation dialog.
type openDeleteSecretDialogMsg struct {
	appName   string
	secretKey string
}

// secretCreatedMsg is sent when a secret is successfully created.
type secretCreatedMsg struct {
	secret  *api.Secret
	appName string
}

// secretCreateErrorMsg is sent when secret creation fails.
type secretCreateErrorMsg struct {
	err     error
	appName string
}

// secretDeletedMsg is sent when a secret is successfully deleted.
type secretDeletedMsg struct {
	secretKey string
	appName   string
}

// secretDeleteErrorMsg is sent when secret deletion fails.
type secretDeleteErrorMsg struct {
	err       error
	appName   string
	secretKey string
}

// NewSecretsModel creates a new secrets model.
func NewSecretsModel(appName string, client api.Client) SecretsModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return SecretsModel{
		appName:   appName,
		secrets:   []api.Secret{},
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
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1),
		errorStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true),
		hiddenStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")),
	}
}

// Init initializes the secrets model.
func (m SecretsModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.loadSecrets())
}

// loadSecrets fetches secrets from the API.
func (m SecretsModel) loadSecrets() tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return secretsLoadedMsg{secrets: []api.Secret{}, err: nil}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		secrets, err := m.apiClient.ListSecrets(ctx, m.appName)
		return secretsLoadedMsg{secrets: secrets, err: err}
	}
}

// Update handles messages for the secrets view.
func (m SecretsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case secretsLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.secrets = msg.secrets
			// Reset cursor if it's out of bounds
			if m.cursor >= len(m.secrets) && len(m.secrets) > 0 {
				m.cursor = len(m.secrets) - 1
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
func (m SecretsModel) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "backspace":
		// Navigate back
		return m, func() tea.Msg { return backFromSecretsMsg{} }

	case "j", "down":
		if len(m.secrets) > 0 && m.cursor < len(m.secrets)-1 {
			m.cursor++
		}
		return m, nil

	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
		}
		return m, nil

	case "a":
		// Add new secret
		return m, func() tea.Msg { return openAddSecretFormMsg{appName: m.appName} }

	case "d":
		// Delete selected secret
		if len(m.secrets) > 0 && m.cursor < len(m.secrets) {
			secret := m.secrets[m.cursor]
			return m, func() tea.Msg {
				return openDeleteSecretDialogMsg{
					appName:   m.appName,
					secretKey: secret.Key,
				}
			}
		}
		return m, nil

	case "r":
		// Refresh secrets list
		m.loading = true
		m.err = nil
		return m, tea.Batch(m.spinner.Tick, m.loadSecrets())
	}

	return m, nil
}

// View renders the secrets view.
func (m SecretsModel) View() string {
	var b strings.Builder

	// Title
	b.WriteString(m.titleStyle.Render(fmt.Sprintf("🔐 Secrets - %s", m.appName)))
	b.WriteString("\n\n")

	// Loading state
	if m.loading {
		b.WriteString(m.spinner.View())
		b.WriteString(" Loading secrets...")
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
			b.WriteString(m.helpStyle.Render("Press 'q' to go back"))
		} else {
			b.WriteString(m.errorStyle.Render("Error: " + m.err.Error()))
			b.WriteString("\n\n")
			b.WriteString(m.helpStyle.Render("Press 'r' to retry, 'q' to go back"))
		}
		return b.String()
	}

	// Empty state
	if len(m.secrets) == 0 {
		b.WriteString("No secrets found.\n\n")
		b.WriteString(m.helpStyle.Render("Press 'a' to add a secret, 'q' to go back"))
		return b.String()
	}

	// Header
	header := fmt.Sprintf("%-30s %-15s %-20s", "KEY", "VALUE", "UPDATED")
	b.WriteString(m.headerStyle.Render(header))
	b.WriteString("\n")

	// Secrets list
	for i, secret := range m.secrets {
		row := m.renderSecretRow(secret)
		if i == m.cursor {
			b.WriteString(m.selectedStyle.Render(row))
		} else {
			b.WriteString(m.normalStyle.Render(row))
		}
		b.WriteString("\n")
	}

	// Help
	b.WriteString(m.helpStyle.Render("↑/k up • ↓/j down • a add • d delete • r refresh • q back"))

	return b.String()
}

// renderSecretRow renders a single secret row.
// Note: Values are always hidden for security.
func (m SecretsModel) renderSecretRow(secret api.Secret) string {
	// Value is always hidden - we only show the key
	hiddenValue := m.hiddenStyle.Render("••••••••")
	updatedAt := formatRelativeTime(secret.UpdatedAt)

	return fmt.Sprintf("%-30s %-15s %-20s",
		truncateString(secret.Key, 30),
		hiddenValue,
		updatedAt,
	)
}

// RenderSecretsList renders a list of secrets with values hidden.
// This is a standalone function for testing purposes.
func RenderSecretsList(secrets []api.Secret) string {
	var b strings.Builder
	for _, secret := range secrets {
		// Only render the key, never the value
		b.WriteString(secret.Key)
		b.WriteString(": ••••••••\n")
	}
	return b.String()
}

// GetAppName returns the app name (for testing).
func (m SecretsModel) GetAppName() string {
	return m.appName
}

// GetSecrets returns the current list of secrets (for testing).
func (m SecretsModel) GetSecrets() []api.Secret {
	return m.secrets
}

// GetCursor returns the current cursor position (for testing).
func (m SecretsModel) GetCursor() int {
	return m.cursor
}

// SetSecrets sets the secrets list (for testing).
func (m *SecretsModel) SetSecrets(secrets []api.Secret) {
	m.secrets = secrets
	m.loading = false
}

// SetCursor sets the cursor position (for testing).
func (m *SecretsModel) SetCursor(cursor int) {
	m.cursor = cursor
}

// IsLoading returns the loading state (for testing).
func (m SecretsModel) IsLoading() bool {
	return m.loading
}
