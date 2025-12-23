// Package tui provides the interactive terminal user interface.
package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/narvanalabs/narvana-cli/internal/api"
)

// EditServiceFormMode represents the current mode of the edit service form.
type EditServiceFormMode int

const (
	EditServiceModeForm EditServiceFormMode = iota
	EditServiceModeStrategySelect
	EditServiceModeBuildTypeSelect
	EditServiceModeDetection
	EditServiceModePreview
	EditServiceModeChangeDiff // New mode for showing change diff before submission
)

// EditServiceFormModel represents a form for editing an existing service's build strategy.
// Implements Requirements: 6.1, 6.2, 6.3, 6.9, 14.2
type EditServiceFormModel struct {
	appName     string
	serviceName string
	service     *api.Service
	mode        EditServiceFormMode

	// Original values for comparison
	originalStrategy  api.BuildStrategy
	originalBuildType api.BuildType
	originalConfig    *api.BuildConfig

	// Current form state
	formState *AddServiceFormState

	// Strategy-specific fields (dynamically shown)
	strategyFields      []textinput.Model
	strategyFieldLabels []string

	// Current focused field index
	focused     int
	totalFields int

	// Sub-models for overlays
	strategySelector BuildStrategySelectorModel
	detectionModel   DetectionResultsModel
	previewModel     PreviewModel

	// API client
	apiClient api.Client

	// Form state
	submitted bool
	cancelled bool
	err       error

	// Change diff state (for Requirement 6.9)
	pendingChanges []ChangeItem

	// Styles
	titleStyle     lipgloss.Style
	labelStyle     lipgloss.Style
	inputStyle     lipgloss.Style
	focusedStyle   lipgloss.Style
	errorStyle     lipgloss.Style
	helpStyle      lipgloss.Style
	containerStyle lipgloss.Style
	sectionStyle   lipgloss.Style
	shortcutStyle  lipgloss.Style
	disabledStyle  lipgloss.Style
	warningStyle   lipgloss.Style
	changedStyle   lipgloss.Style
	addedStyle     lipgloss.Style
	removedStyle   lipgloss.Style
}

// ChangeItem represents a single change in the diff display.
// Implements Requirement 6.9 - Show diff of changes before submitting.
type ChangeItem struct {
	Field    string
	OldValue string
	NewValue string
}


// EditServiceFormSubmittedMsg is sent when the edit form is submitted.
type EditServiceFormSubmittedMsg struct {
	AppName       string
	ServiceName   string
	BuildStrategy api.BuildStrategy
	BuildConfig   *api.BuildConfig
}

// EditServiceFormCancelledMsg is sent when the edit form is cancelled.
type EditServiceFormCancelledMsg struct{}

// NewEditServiceForm creates a new edit service form pre-populated with current values.
// Implements Requirement 6.2 - Display current strategy as default value.
func NewEditServiceForm(appName string, service *api.Service, client api.Client) EditServiceFormModel {
	// Initialize form state with current service values
	formState := NewAddServiceFormState()
	formState.BuildStrategy = service.BuildStrategy
	if service.BuildConfig != nil {
		formState.BuildConfig = service.BuildConfig
	}

	// Determine build type from service
	buildType := api.BuildTypePureNix
	if service.BuildStrategy == api.BuildStrategyDockerfile || service.BuildStrategy == api.BuildStrategyNixpacks {
		buildType = api.BuildTypeOCI
	}
	formState.BuildType = buildType

	m := EditServiceFormModel{
		appName:           appName,
		serviceName:       service.Name,
		service:           service,
		mode:              EditServiceModeForm,
		originalStrategy:  service.BuildStrategy,
		originalBuildType: buildType,
		originalConfig:    service.BuildConfig,
		formState:         formState,
		strategyFields:    []textinput.Model{},
		strategyFieldLabels: []string{},
		focused:           0,
		apiClient:         client,
		submitted:         false,
		cancelled:         false,
		pendingChanges:    []ChangeItem{},

		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1),
		labelStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			Width(18),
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
		sectionStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Bold(true),
		shortcutStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")).
			Bold(true),
		disabledStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")),
		warningStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")),
		changedStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")).
			Bold(true),
		addedStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")),
		removedStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")),
	}

	// Initialize strategy selector
	m.strategySelector = NewBuildStrategySelectorModel()
	m.strategySelector.SetSelected(service.BuildStrategy)
	m.strategySelector.SetFocused(false)

	// Update strategy-specific fields
	m.updateStrategyFields()
	m.populateStrategyFieldsFromConfig()

	return m
}

// Init initializes the edit service form.
func (m EditServiceFormModel) Init() tea.Cmd {
	return textinput.Blink
}

// updateStrategyFields updates the strategy-specific form fields based on current strategy.
func (m *EditServiceFormModel) updateStrategyFields() {
	fields := GetStrategyFields(m.formState.BuildStrategy)
	m.strategyFields = make([]textinput.Model, len(fields))
	m.strategyFieldLabels = make([]string, len(fields))

	for i, field := range fields {
		ti := textinput.New()
		ti.Placeholder = field.Placeholder
		if field.Default != "" {
			ti.SetValue(field.Default)
		}
		m.strategyFields[i] = ti
		m.strategyFieldLabels[i] = field.Label
	}

	// Calculate total fields: 2 (strategy, build type) + strategy-specific
	m.totalFields = 2 + len(m.strategyFields)
}

// populateStrategyFieldsFromConfig populates strategy fields from BuildConfig.
func (m *EditServiceFormModel) populateStrategyFieldsFromConfig() {
	if m.formState.BuildConfig == nil {
		return
	}

	config := m.formState.BuildConfig
	for i, label := range m.strategyFieldLabels {
		switch label {
		case "Go Version":
			if config.GoVersion != "" {
				m.strategyFields[i].SetValue(config.GoVersion)
			}
		case "Entry Point":
			if config.EntryPoint != "" {
				m.strategyFields[i].SetValue(config.EntryPoint)
			}
		case "CGO Enabled":
			if config.CGOEnabled {
				m.strategyFields[i].SetValue("true")
			}
		case "Node Version":
			if config.NodeVersion != "" {
				m.strategyFields[i].SetValue(config.NodeVersion)
			}
		case "Package Manager":
			if config.PackageManager != "" {
				m.strategyFields[i].SetValue(config.PackageManager)
			}
		case "Build Command":
			if config.BuildCommand != "" {
				m.strategyFields[i].SetValue(config.BuildCommand)
			}
		case "Start Command":
			if config.StartCommand != "" {
				m.strategyFields[i].SetValue(config.StartCommand)
			}
		case "Rust Edition":
			if config.RustEdition != "" {
				m.strategyFields[i].SetValue(config.RustEdition)
			}
		case "Python Version":
			if config.PythonVersion != "" {
				m.strategyFields[i].SetValue(config.PythonVersion)
			}
		}
	}
}


// Update handles messages for the edit service form.
func (m EditServiceFormModel) Update(msg tea.Msg) (EditServiceFormModel, tea.Cmd) {
	var cmds []tea.Cmd

	// Handle mode-specific updates
	switch m.mode {
	case EditServiceModeStrategySelect:
		return m.handleStrategySelectMode(msg)
	case EditServiceModeBuildTypeSelect:
		return m.handleBuildTypeSelectMode(msg)
	case EditServiceModeDetection:
		return m.handleDetectionMode(msg)
	case EditServiceModePreview:
		return m.handlePreviewMode(msg)
	case EditServiceModeChangeDiff:
		return m.handleChangeDiffMode(msg)
	}

	// Form mode
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			return m.nextField()

		case "shift+tab", "up":
			return m.prevField()

		case "enter":
			// If on strategy field, open strategy selector
			if m.focused == 0 {
				m.mode = EditServiceModeStrategySelect
				m.strategySelector = NewBuildStrategySelectorModel()
				m.strategySelector.SetSelected(m.formState.BuildStrategy)
				m.strategySelector.SetFocused(true)
				return m, nil
			}
			// If on build type field, open build type selector
			if m.focused == 1 {
				// Only allow selection if build type is editable
				if IsBuildTypeEditable(m.formState.BuildStrategy) {
					m.mode = EditServiceModeBuildTypeSelect
					return m, nil
				}
				return m, nil
			}
			// Otherwise show change diff before submission (Requirement 6.9)
			return m.showChangeDiff()

		case "esc":
			m.cancelled = true
			return m, func() tea.Msg {
				return EditServiceFormCancelledMsg{}
			}

		case "d", "D":
			// D for detect - only if service has git repo
			if m.service.GitRepo != "" {
				m.mode = EditServiceModeDetection
				m.detectionModel = NewDetectionResultsModel(m.apiClient, m.service.GitRepo)
				return m, m.detectionModel.Init()
			}
			return m, nil

		case "p", "P":
			// P for preview - only if strategy is selected and has git repo
			if m.formState.BuildStrategy != "" && m.service.GitRepo != "" {
				m.mode = EditServiceModePreview
				m.previewModel = NewPreviewModel(m.apiClient, m.service.GitRepo, m.formState.BuildStrategy, m.buildConfigFromFields())
				return m, m.previewModel.Init()
			}
			return m, nil
		}
	}

	// Update the focused input
	cmd := m.updateFocusedInput(msg)
	if cmd != nil {
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

// handleStrategySelectMode handles updates in strategy selection mode.
func (m EditServiceFormModel) handleStrategySelectMode(msg tea.Msg) (EditServiceFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case StrategySelectedMsg:
		m.formState.BuildStrategy = msg.Strategy
		// Enforce OCI build type for dockerfile/nixpacks
		m.formState.BuildType = EnforceBuildType(msg.Strategy, m.formState.BuildType)
		m.updateStrategyFields()
		m.mode = EditServiceModeForm
		return m, nil

	case StrategyCancelledMsg:
		m.mode = EditServiceModeForm
		return m, nil

	default:
		newSelector, cmd := m.strategySelector.Update(msg)
		m.strategySelector = newSelector
		return m, cmd
	}
}

// handleBuildTypeSelectMode handles updates in build type selection mode.
func (m EditServiceFormModel) handleBuildTypeSelectMode(msg tea.Msg) (EditServiceFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "1", "p", "P":
			m.formState.BuildType = api.BuildTypePureNix
			m.mode = EditServiceModeForm
			return m, nil
		case "2", "o", "O":
			m.formState.BuildType = api.BuildTypeOCI
			m.mode = EditServiceModeForm
			return m, nil
		case "esc":
			m.mode = EditServiceModeForm
			return m, nil
		}
	}
	return m, nil
}

// handleDetectionMode handles updates in detection mode.
func (m EditServiceFormModel) handleDetectionMode(msg tea.Msg) (EditServiceFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case DetectionAcceptedMsg:
		// Apply detection results to form state
		ApplyDetectionToFormState(m.formState, msg.Result)
		m.updateStrategyFields()
		m.populateStrategyFieldsFromConfig()
		m.mode = EditServiceModeForm
		return m, nil

	case DetectionCancelledMsg:
		m.mode = EditServiceModeForm
		return m, nil

	default:
		newDetection, cmd := m.detectionModel.Update(msg)
		m.detectionModel = newDetection
		return m, cmd
	}
}

// handlePreviewMode handles updates in preview mode.
func (m EditServiceFormModel) handlePreviewMode(msg tea.Msg) (EditServiceFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case PreviewAcceptedMsg:
		m.mode = EditServiceModeForm
		return m, nil

	case PreviewCancelledMsg, PreviewEditMsg:
		m.mode = EditServiceModeForm
		return m, nil

	default:
		newPreview, cmd := m.previewModel.Update(msg)
		m.previewModel = newPreview
		return m, cmd
	}
}

// handleChangeDiffMode handles updates in change diff mode.
// Implements Requirement 6.9 - Show diff of changes before submitting.
func (m EditServiceFormModel) handleChangeDiffMode(msg tea.Msg) (EditServiceFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "y", "Y", "enter":
			// Confirm and submit
			return m.submitForm()
		case "n", "N", "esc":
			// Cancel and go back to form
			m.mode = EditServiceModeForm
			return m, nil
		}
	}
	return m, nil
}

// showChangeDiff calculates changes and shows the diff view.
// Implements Requirement 6.9 - Show diff of changes before submitting.
func (m EditServiceFormModel) showChangeDiff() (EditServiceFormModel, tea.Cmd) {
	// Calculate changes
	m.pendingChanges = m.calculateChanges()

	// If no changes, submit directly
	if len(m.pendingChanges) == 0 {
		return m.submitForm()
	}

	// Show change diff mode
	m.mode = EditServiceModeChangeDiff
	return m, nil
}

// calculateChanges computes the list of changes between original and current values.
// Implements Requirement 6.9 - Show diff of changes before submitting.
func (m *EditServiceFormModel) calculateChanges() []ChangeItem {
	var changes []ChangeItem

	// Check strategy change
	if m.formState.BuildStrategy != m.originalStrategy {
		changes = append(changes, ChangeItem{
			Field:    "Build Strategy",
			OldValue: string(m.originalStrategy),
			NewValue: string(m.formState.BuildStrategy),
		})
	}

	// Check build type change
	if m.formState.BuildType != m.originalBuildType {
		changes = append(changes, ChangeItem{
			Field:    "Build Type",
			OldValue: string(m.originalBuildType),
			NewValue: string(m.formState.BuildType),
		})
	}

	// Check config changes
	newConfig := m.buildConfigFromFields()
	oldConfig := m.originalConfig
	if oldConfig == nil {
		oldConfig = &api.BuildConfig{}
	}

	// Go Version
	if newConfig.GoVersion != oldConfig.GoVersion {
		changes = append(changes, ChangeItem{
			Field:    "Go Version",
			OldValue: oldConfig.GoVersion,
			NewValue: newConfig.GoVersion,
		})
	}

	// Entry Point
	if newConfig.EntryPoint != oldConfig.EntryPoint {
		changes = append(changes, ChangeItem{
			Field:    "Entry Point",
			OldValue: oldConfig.EntryPoint,
			NewValue: newConfig.EntryPoint,
		})
	}

	// CGO Enabled
	if newConfig.CGOEnabled != oldConfig.CGOEnabled {
		oldCGO := "false"
		newCGO := "false"
		if oldConfig.CGOEnabled {
			oldCGO = "true"
		}
		if newConfig.CGOEnabled {
			newCGO = "true"
		}
		changes = append(changes, ChangeItem{
			Field:    "CGO Enabled",
			OldValue: oldCGO,
			NewValue: newCGO,
		})
	}

	// Node Version
	if newConfig.NodeVersion != oldConfig.NodeVersion {
		changes = append(changes, ChangeItem{
			Field:    "Node Version",
			OldValue: oldConfig.NodeVersion,
			NewValue: newConfig.NodeVersion,
		})
	}

	// Package Manager
	if newConfig.PackageManager != oldConfig.PackageManager {
		changes = append(changes, ChangeItem{
			Field:    "Package Manager",
			OldValue: oldConfig.PackageManager,
			NewValue: newConfig.PackageManager,
		})
	}

	// Build Command
	if newConfig.BuildCommand != oldConfig.BuildCommand {
		changes = append(changes, ChangeItem{
			Field:    "Build Command",
			OldValue: oldConfig.BuildCommand,
			NewValue: newConfig.BuildCommand,
		})
	}

	// Start Command
	if newConfig.StartCommand != oldConfig.StartCommand {
		changes = append(changes, ChangeItem{
			Field:    "Start Command",
			OldValue: oldConfig.StartCommand,
			NewValue: newConfig.StartCommand,
		})
	}

	// Rust Edition
	if newConfig.RustEdition != oldConfig.RustEdition {
		changes = append(changes, ChangeItem{
			Field:    "Rust Edition",
			OldValue: oldConfig.RustEdition,
			NewValue: newConfig.RustEdition,
		})
	}

	// Python Version
	if newConfig.PythonVersion != oldConfig.PythonVersion {
		changes = append(changes, ChangeItem{
			Field:    "Python Version",
			OldValue: oldConfig.PythonVersion,
			NewValue: newConfig.PythonVersion,
		})
	}

	return changes
}

// nextField moves focus to the next field.
func (m EditServiceFormModel) nextField() (EditServiceFormModel, tea.Cmd) {
	m.blurCurrentField()
	m.focused = (m.focused + 1) % m.totalFields
	m.focusCurrentField()
	return m, nil
}

// prevField moves focus to the previous field.
func (m EditServiceFormModel) prevField() (EditServiceFormModel, tea.Cmd) {
	m.blurCurrentField()
	m.focused = (m.focused - 1 + m.totalFields) % m.totalFields
	m.focusCurrentField()
	return m, nil
}

// blurCurrentField removes focus from the current field.
func (m *EditServiceFormModel) blurCurrentField() {
	if m.focused >= 2 {
		idx := m.focused - 2
		if idx >= 0 && idx < len(m.strategyFields) {
			m.strategyFields[idx].Blur()
		}
	}
}

// focusCurrentField sets focus on the current field.
func (m *EditServiceFormModel) focusCurrentField() {
	if m.focused >= 2 {
		idx := m.focused - 2
		if idx >= 0 && idx < len(m.strategyFields) {
			m.strategyFields[idx].Focus()
		}
	}
}

// updateFocusedInput updates the currently focused input.
func (m *EditServiceFormModel) updateFocusedInput(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	if m.focused >= 2 {
		idx := m.focused - 2
		if idx >= 0 && idx < len(m.strategyFields) {
			m.strategyFields[idx], cmd = m.strategyFields[idx].Update(msg)
		}
	}
	return cmd
}


// buildConfigFromFields creates a BuildConfig from the current form field values.
func (m *EditServiceFormModel) buildConfigFromFields() *api.BuildConfig {
	config := &api.BuildConfig{}

	for i, label := range m.strategyFieldLabels {
		value := m.strategyFields[i].Value()
		if value == "" {
			continue
		}

		switch label {
		case "Go Version":
			config.GoVersion = value
		case "Entry Point":
			config.EntryPoint = value
		case "CGO Enabled":
			config.CGOEnabled = value == "true" || value == "yes" || value == "1"
		case "Node Version":
			config.NodeVersion = value
		case "Package Manager":
			config.PackageManager = value
		case "Build Command":
			config.BuildCommand = value
		case "Start Command":
			config.StartCommand = value
		case "Rust Edition":
			config.RustEdition = value
		case "Python Version":
			config.PythonVersion = value
		case "Dockerfile Path":
			config.EntryPoint = value
		case "Build Context":
			config.BuildCommand = value
		}
	}

	return config
}

// submitForm validates and submits the form.
// Implements Requirement 6.3 - Call update service API with new strategy.
func (m EditServiceFormModel) submitForm() (EditServiceFormModel, tea.Cmd) {
	m.submitted = true

	// Build the config from form fields
	buildConfig := m.buildConfigFromFields()

	return m, func() tea.Msg {
		return EditServiceFormSubmittedMsg{
			AppName:       m.appName,
			ServiceName:   m.serviceName,
			BuildStrategy: m.formState.BuildStrategy,
			BuildConfig:   buildConfig,
		}
	}
}

// hasChanges returns true if the form has changes from the original values.
func (m *EditServiceFormModel) hasChanges() bool {
	if m.formState.BuildStrategy != m.originalStrategy {
		return true
	}
	if m.formState.BuildType != m.originalBuildType {
		return true
	}
	// Could add more detailed config comparison here
	return false
}

// View renders the edit service form.
func (m EditServiceFormModel) View() string {
	// Render based on current mode
	switch m.mode {
	case EditServiceModeStrategySelect:
		return m.strategySelector.View()
	case EditServiceModeBuildTypeSelect:
		return m.renderBuildTypeSelector()
	case EditServiceModeDetection:
		return m.detectionModel.View()
	case EditServiceModePreview:
		return m.previewModel.View()
	case EditServiceModeChangeDiff:
		return m.renderChangeDiff()
	}

	return m.renderForm()
}

// renderForm renders the main form view.
func (m EditServiceFormModel) renderForm() string {
	var b strings.Builder

	// Title
	b.WriteString(m.titleStyle.Render(fmt.Sprintf("Edit Service - %s/%s", m.appName, m.serviceName)))
	b.WriteString("\n\n")

	// Service info section
	b.WriteString(m.sectionStyle.Render("─── Service Info ───"))
	b.WriteString("\n\n")

	// Show current source info (read-only)
	b.WriteString(m.labelStyle.Render("Source Type"))
	b.WriteString(": ")
	b.WriteString(m.disabledStyle.Render(string(m.service.SourceType)))
	b.WriteString("\n")

	if m.service.GitRepo != "" {
		b.WriteString(m.labelStyle.Render("Git Repo"))
		b.WriteString(": ")
		b.WriteString(m.disabledStyle.Render(m.service.GitRepo))
		b.WriteString("\n")
	}

	// Build Configuration section
	b.WriteString("\n")
	b.WriteString(m.sectionStyle.Render("─── Build Configuration ───"))
	b.WriteString("\n\n")

	// Strategy field
	strategyValue := fmt.Sprintf("[%s]", m.formState.BuildStrategy)
	if m.formState.BuildStrategy != m.originalStrategy {
		strategyValue = m.changedStyle.Render(strategyValue + " (changed)")
	}
	if m.focused == 0 {
		strategyValue = m.focusedStyle.Render(strategyValue + " ▼")
	}
	m.renderField(&b, 0, "Strategy", strategyValue)

	// Build Type field
	buildTypeValue := fmt.Sprintf("[%s]", m.formState.BuildType)
	if !IsBuildTypeEditable(m.formState.BuildStrategy) {
		buildTypeValue = m.disabledStyle.Render(buildTypeValue + " (auto)")
	} else {
		if m.formState.BuildType != m.originalBuildType {
			buildTypeValue = m.changedStyle.Render(buildTypeValue + " (changed)")
		}
		if m.focused == 1 {
			buildTypeValue = m.focusedStyle.Render(buildTypeValue + " ▼")
		}
	}
	m.renderField(&b, 1, "Build Type", buildTypeValue)

	// Strategy-specific fields
	if len(m.strategyFields) > 0 {
		b.WriteString("\n")
		b.WriteString(m.sectionStyle.Render("─── " + string(m.formState.BuildStrategy) + " Options ───"))
		b.WriteString("\n\n")

		for i, field := range m.strategyFields {
			m.renderField(&b, 2+i, m.strategyFieldLabels[i], field.View())
		}
	}

	// Warning if strategy changed
	if m.formState.BuildStrategy != m.originalStrategy {
		b.WriteString("\n")
		b.WriteString(m.warningStyle.Render("⚠ Changing build strategy may require code changes"))
		b.WriteString("\n")
	}

	// Error message
	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(m.errorStyle.Render("Error: " + m.err.Error()))
	}

	// Shortcuts
	b.WriteString("\n\n")
	shortcuts := []string{}
	if m.service.GitRepo != "" {
		shortcuts = append(shortcuts, m.shortcutStyle.Render("[D]")+" Detect")
	}
	if m.formState.BuildStrategy != "" && m.service.GitRepo != "" {
		shortcuts = append(shortcuts, m.shortcutStyle.Render("[P]")+" Preview")
	}
	if len(shortcuts) > 0 {
		b.WriteString(strings.Join(shortcuts, "  "))
		b.WriteString("\n\n")
	}

	// Help
	b.WriteString(m.helpStyle.Render("tab/↓ next • shift+tab/↑ prev • enter submit/select • esc cancel"))

	return m.containerStyle.Render(b.String())
}

// renderField renders a single form field.
func (m *EditServiceFormModel) renderField(b *strings.Builder, idx int, label, value string) {
	if idx == m.focused {
		b.WriteString(m.focusedStyle.Render(m.labelStyle.Render(label)))
	} else {
		b.WriteString(m.labelStyle.Render(label))
	}
	b.WriteString(": ")
	b.WriteString(value)
	b.WriteString("\n")
}

// renderBuildTypeSelector renders the build type selection overlay.
func (m EditServiceFormModel) renderBuildTypeSelector() string {
	var b strings.Builder

	b.WriteString(m.titleStyle.Render("Select Build Type"))
	b.WriteString("\n\n")

	// Pure-nix option
	pureNixDesc := "Build using pure Nix derivations (recommended for reproducibility)"
	if m.formState.BuildType == api.BuildTypePureNix {
		b.WriteString(m.focusedStyle.Render("> [1] pure-nix"))
	} else {
		b.WriteString("  [1] pure-nix")
	}
	b.WriteString("\n")
	b.WriteString("      ")
	b.WriteString(m.helpStyle.Render(pureNixDesc))
	b.WriteString("\n\n")

	// OCI option
	ociDesc := "Build as OCI container image (for Docker/Podman deployment)"
	if m.formState.BuildType == api.BuildTypeOCI {
		b.WriteString(m.focusedStyle.Render("> [2] oci"))
	} else {
		b.WriteString("  [2] oci")
	}
	b.WriteString("\n")
	b.WriteString("      ")
	b.WriteString(m.helpStyle.Render(ociDesc))
	b.WriteString("\n\n")

	b.WriteString(m.helpStyle.Render("1/p pure-nix • 2/o oci • esc cancel"))

	return m.containerStyle.Render(b.String())
}

// renderChangeDiff renders the change diff view before submission.
// Implements Requirement 6.9 - Show diff of changes before submitting.
func (m EditServiceFormModel) renderChangeDiff() string {
	var b strings.Builder

	b.WriteString(m.titleStyle.Render("Review Changes"))
	b.WriteString("\n\n")

	b.WriteString(m.sectionStyle.Render(fmt.Sprintf("─── Changes to %s/%s ───", m.appName, m.serviceName)))
	b.WriteString("\n\n")

	if len(m.pendingChanges) == 0 {
		b.WriteString(m.helpStyle.Render("No changes detected."))
		b.WriteString("\n")
	} else {
		for _, change := range m.pendingChanges {
			b.WriteString(m.labelStyle.Render(change.Field))
			b.WriteString(":\n")

			// Show old value (if any)
			if change.OldValue != "" {
				b.WriteString("  ")
				b.WriteString(m.removedStyle.Render("- " + change.OldValue))
				b.WriteString("\n")
			} else {
				b.WriteString("  ")
				b.WriteString(m.removedStyle.Render("- (empty)"))
				b.WriteString("\n")
			}

			// Show new value (if any)
			if change.NewValue != "" {
				b.WriteString("  ")
				b.WriteString(m.addedStyle.Render("+ " + change.NewValue))
				b.WriteString("\n")
			} else {
				b.WriteString("  ")
				b.WriteString(m.addedStyle.Render("+ (empty)"))
				b.WriteString("\n")
			}

			b.WriteString("\n")
		}
	}

	// Warning about strategy change
	for _, change := range m.pendingChanges {
		if change.Field == "Build Strategy" {
			b.WriteString(m.warningStyle.Render("⚠ Changing build strategy may require code changes or a rebuild"))
			b.WriteString("\n\n")
			break
		}
	}

	b.WriteString(m.sectionStyle.Render("─── Confirm ───"))
	b.WriteString("\n\n")
	b.WriteString("Apply these changes?\n\n")
	b.WriteString(m.helpStyle.Render("y/enter confirm • n/esc cancel"))

	return m.containerStyle.Render(b.String())
}

// GetPendingChanges returns the list of pending changes (for testing).
func (m EditServiceFormModel) GetPendingChanges() []ChangeItem {
	return m.pendingChanges
}

// IsSubmitted returns true if the form was submitted.
func (m EditServiceFormModel) IsSubmitted() bool {
	return m.submitted
}

// IsCancelled returns true if the form was cancelled.
func (m EditServiceFormModel) IsCancelled() bool {
	return m.cancelled
}

// GetFormState returns the current form state.
func (m EditServiceFormModel) GetFormState() *AddServiceFormState {
	return m.formState
}

// GetMode returns the current form mode.
func (m EditServiceFormModel) GetMode() EditServiceFormMode {
	return m.mode
}

// SetMode sets the form mode (for testing).
func (m *EditServiceFormModel) SetMode(mode EditServiceFormMode) {
	m.mode = mode
}

// GetFocused returns the currently focused field index.
func (m EditServiceFormModel) GetFocused() int {
	return m.focused
}

// SetFocused sets the focused field index (for testing).
func (m *EditServiceFormModel) SetFocused(idx int) {
	m.blurCurrentField()
	m.focused = idx
	m.focusCurrentField()
}

// GetBuildStrategy returns the current build strategy.
func (m EditServiceFormModel) GetBuildStrategy() api.BuildStrategy {
	return m.formState.BuildStrategy
}

// SetBuildStrategy sets the build strategy (for testing).
func (m *EditServiceFormModel) SetBuildStrategy(strategy api.BuildStrategy) {
	m.formState.BuildStrategy = strategy
	m.formState.BuildType = EnforceBuildType(strategy, m.formState.BuildType)
	m.updateStrategyFields()
}

// GetBuildType returns the current build type.
func (m EditServiceFormModel) GetBuildType() api.BuildType {
	return m.formState.BuildType
}

// GetError returns any validation error.
func (m EditServiceFormModel) GetError() error {
	return m.err
}

// HasChanges returns true if the form has changes from original values.
func (m EditServiceFormModel) HasChanges() bool {
	return m.hasChanges()
}
