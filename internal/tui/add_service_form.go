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

// AddServiceFormMode represents the current mode of the add service form.
type AddServiceFormMode int

const (
	AddServiceModeForm AddServiceFormMode = iota
	AddServiceModeStrategySelect
	AddServiceModeBuildTypeSelect
	AddServiceModeDetection
	AddServiceModePreview
	AddServiceModeTemplates
	AddServiceModeEntryPoint
)

// EnhancedAddServiceFormModel represents an enhanced form for adding a new service.
// This form integrates build strategy selection, build type, strategy-specific config fields,
// keyboard shortcuts (D for detect, P for preview, T for templates), and proper form submission.
// Implements Requirements: 1.1, 2.1-2.6, 14.5, 14.6
type EnhancedAddServiceFormModel struct {
	appName string
	mode    AddServiceFormMode

	// Form state
	formState *AddServiceFormState

	// Basic fields
	nameInput       textinput.Model
	gitRepoInput    textinput.Model
	gitRefInput     textinput.Model
	flakeOutputInput textinput.Model
	flakeURIInput   textinput.Model
	imageInput      textinput.Model

	// Strategy-specific fields (dynamically shown)
	strategyFields []textinput.Model
	strategyFieldLabels []string

	// Current focused field index
	focused int
	totalFields int

	// Sub-models for overlays
	strategySelector BuildStrategySelectorModel
	templateSelector TemplateSelectorModel
	detectionModel   DetectionResultsModel
	previewModel     PreviewModel
	entryPointModel  EntryPointSelectorModel

	// API client
	apiClient api.Client

	// Form state
	submitted bool
	cancelled bool
	err       error

	// Styles
	titleStyle       lipgloss.Style
	labelStyle       lipgloss.Style
	inputStyle       lipgloss.Style
	focusedStyle     lipgloss.Style
	errorStyle       lipgloss.Style
	helpStyle        lipgloss.Style
	containerStyle   lipgloss.Style
	sectionStyle     lipgloss.Style
	shortcutStyle    lipgloss.Style
	disabledStyle    lipgloss.Style
	warningStyle     lipgloss.Style
}

// EnhancedServiceFormSubmittedMsg is sent when the enhanced form is submitted.
type EnhancedServiceFormSubmittedMsg struct {
	AppName       string
	Name          string
	GitRepo       string
	GitRef        string
	FlakeOutput   string
	FlakeURI      string
	Image         string
	BuildStrategy api.BuildStrategy
	BuildConfig   *api.BuildConfig
}

// EnhancedServiceFormCancelledMsg is sent when the enhanced form is cancelled.
type EnhancedServiceFormCancelledMsg struct{}

// NewEnhancedAddServiceForm creates a new enhanced add service form.
// Implements Requirement 1.1 - Display build strategy selection field.
func NewEnhancedAddServiceForm(appName string, client api.Client) EnhancedAddServiceFormModel {
	// Initialize basic text inputs
	nameInput := textinput.New()
	nameInput.Placeholder = "my-service"
	nameInput.Focus()

	gitRepoInput := textinput.New()
	gitRepoInput.Placeholder = "github.com/owner/repo"

	gitRefInput := textinput.New()
	gitRefInput.Placeholder = "main (default)"

	flakeOutputInput := textinput.New()
	flakeOutputInput.Placeholder = "packages.x86_64-linux.default"

	flakeURIInput := textinput.New()
	flakeURIInput.Placeholder = "github:owner/repo#output"

	imageInput := textinput.New()
	imageInput.Placeholder = "docker.io/postgres:16"

	// Initialize form state with defaults
	formState := NewAddServiceFormState()

	m := EnhancedAddServiceFormModel{
		appName:          appName,
		mode:             AddServiceModeForm,
		formState:        formState,
		nameInput:        nameInput,
		gitRepoInput:     gitRepoInput,
		gitRefInput:      gitRefInput,
		flakeOutputInput: flakeOutputInput,
		flakeURIInput:    flakeURIInput,
		imageInput:       imageInput,
		strategyFields:   []textinput.Model{},
		strategyFieldLabels: []string{},
		focused:          0,
		apiClient:        client,
		submitted:        false,
		cancelled:        false,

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
	}

	// Initialize strategy selector
	m.strategySelector = NewBuildStrategySelectorModel()
	m.strategySelector.SetFocused(false)

	// Initialize template selector
	m.templateSelector = NewTemplateSelectorModel()
	m.templateSelector.SetFocused(false)

	// Update strategy-specific fields
	m.updateStrategyFields()

	return m
}

// Init initializes the enhanced add service form.
func (m EnhancedAddServiceFormModel) Init() tea.Cmd {
	return textinput.Blink
}

// updateStrategyFields updates the strategy-specific form fields based on current strategy.
// Implements Requirements 2.1, 2.2, 2.3, 2.4 - Display strategy-specific configuration fields.
func (m *EnhancedAddServiceFormModel) updateStrategyFields() {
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

	// Calculate total fields: 6 basic + 2 (strategy, build type) + strategy-specific
	m.totalFields = 8 + len(m.strategyFields)
}

// populateStrategyFieldsFromConfig populates strategy fields from BuildConfig.
func (m *EnhancedAddServiceFormModel) populateStrategyFieldsFromConfig() {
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


// Update handles messages for the enhanced add service form.
func (m EnhancedAddServiceFormModel) Update(msg tea.Msg) (EnhancedAddServiceFormModel, tea.Cmd) {
	var cmds []tea.Cmd

	// Handle mode-specific updates
	switch m.mode {
	case AddServiceModeStrategySelect:
		return m.handleStrategySelectMode(msg)
	case AddServiceModeBuildTypeSelect:
		return m.handleBuildTypeSelectMode(msg)
	case AddServiceModeDetection:
		return m.handleDetectionMode(msg)
	case AddServiceModePreview:
		return m.handlePreviewMode(msg)
	case AddServiceModeTemplates:
		return m.handleTemplatesMode(msg)
	case AddServiceModeEntryPoint:
		return m.handleEntryPointMode(msg)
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
			if m.focused == 6 {
				m.mode = AddServiceModeStrategySelect
				m.strategySelector = NewBuildStrategySelectorModel()
				m.strategySelector.SetSelected(m.formState.BuildStrategy)
				m.strategySelector.SetFocused(true)
				return m, nil
			}
			// If on build type field, open build type selector
			if m.focused == 7 {
				// Only allow selection if build type is editable
				if IsBuildTypeEditable(m.formState.BuildStrategy) {
					m.mode = AddServiceModeBuildTypeSelect
					return m, nil
				}
				return m, nil
			}
			// Otherwise submit form
			return m.submitForm()

		case "esc":
			m.cancelled = true
			return m, func() tea.Msg {
				return EnhancedServiceFormCancelledMsg{}
			}

		// Keyboard shortcuts (Requirements 14.5, 14.6)
		case "d", "D":
			// D for detect - only if git repo is provided
			if m.gitRepoInput.Value() != "" {
				m.mode = AddServiceModeDetection
				m.detectionModel = NewDetectionResultsModel(m.apiClient, m.gitRepoInput.Value())
				return m, m.detectionModel.Init()
			}
			return m, nil

		case "p", "P":
			// P for preview - only if strategy is selected
			if m.formState.BuildStrategy != "" && m.gitRepoInput.Value() != "" {
				m.mode = AddServiceModePreview
				m.previewModel = NewPreviewModel(m.apiClient, m.gitRepoInput.Value(), m.formState.BuildStrategy, m.buildConfigFromFields())
				return m, m.previewModel.Init()
			}
			return m, nil

		case "t", "T":
			// T for templates
			m.mode = AddServiceModeTemplates
			m.templateSelector = NewTemplateSelectorModel()
			m.templateSelector.SetFocused(true)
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
func (m EnhancedAddServiceFormModel) handleStrategySelectMode(msg tea.Msg) (EnhancedAddServiceFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case StrategySelectedMsg:
		m.formState.BuildStrategy = msg.Strategy
		// Enforce OCI build type for dockerfile/nixpacks (Requirement 2.8)
		m.formState.BuildType = EnforceBuildType(msg.Strategy, m.formState.BuildType)
		m.updateStrategyFields()
		m.mode = AddServiceModeForm
		return m, nil

	case StrategyCancelledMsg:
		m.mode = AddServiceModeForm
		return m, nil

	default:
		newSelector, cmd := m.strategySelector.Update(msg)
		m.strategySelector = newSelector
		return m, cmd
	}
}

// handleBuildTypeSelectMode handles updates in build type selection mode.
func (m EnhancedAddServiceFormModel) handleBuildTypeSelectMode(msg tea.Msg) (EnhancedAddServiceFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "1", "p", "P":
			// Select pure-nix
			m.formState.BuildType = api.BuildTypePureNix
			m.mode = AddServiceModeForm
			return m, nil
		case "2", "o", "O":
			// Select oci
			m.formState.BuildType = api.BuildTypeOCI
			m.mode = AddServiceModeForm
			return m, nil
		case "esc":
			m.mode = AddServiceModeForm
			return m, nil
		}
	}
	return m, nil
}

// handleDetectionMode handles updates in detection mode.
func (m EnhancedAddServiceFormModel) handleDetectionMode(msg tea.Msg) (EnhancedAddServiceFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case DetectionAcceptedMsg:
		// Apply detection results to form state
		ApplyDetectionToFormState(m.formState, msg.Result)
		m.updateStrategyFields()
		m.populateStrategyFieldsFromConfig()
		
		// Check if we need entry point selection
		if m.formState.HasMultipleEntryPoints() {
			m.mode = AddServiceModeEntryPoint
			m.entryPointModel = NewEntryPointSelectorModel(m.formState.GetEntryPoints())
			return m, nil
		}
		
		m.mode = AddServiceModeForm
		return m, nil

	case DetectionCancelledMsg:
		m.mode = AddServiceModeForm
		return m, nil

	default:
		newDetection, cmd := m.detectionModel.Update(msg)
		m.detectionModel = newDetection
		return m, cmd
	}
}

// handlePreviewMode handles updates in preview mode.
func (m EnhancedAddServiceFormModel) handlePreviewMode(msg tea.Msg) (EnhancedAddServiceFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case PreviewAcceptedMsg:
		m.mode = AddServiceModeForm
		return m, nil

	case PreviewCancelledMsg, PreviewEditMsg:
		m.mode = AddServiceModeForm
		return m, nil

	default:
		newPreview, cmd := m.previewModel.Update(msg)
		m.previewModel = newPreview
		return m, cmd
	}
}

// handleTemplatesMode handles updates in templates mode.
func (m EnhancedAddServiceFormModel) handleTemplatesMode(msg tea.Msg) (EnhancedAddServiceFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case TemplateSelectedMsg:
		// Apply template to form state
		ApplyTemplate(msg.Template, m.formState)
		m.updateStrategyFields()
		m.populateStrategyFieldsFromConfig()
		m.mode = AddServiceModeForm
		return m, nil

	case TemplateCancelledMsg:
		m.mode = AddServiceModeForm
		return m, nil

	default:
		newTemplate, cmd := m.templateSelector.Update(msg)
		m.templateSelector = newTemplate
		return m, cmd
	}
}

// handleEntryPointMode handles updates in entry point selection mode.
func (m EnhancedAddServiceFormModel) handleEntryPointMode(msg tea.Msg) (EnhancedAddServiceFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case EntryPointSelectedMsg:
		m.formState.SelectedEntryPoint = msg.EntryPoint
		if m.formState.BuildConfig == nil {
			m.formState.BuildConfig = &api.BuildConfig{}
		}
		m.formState.BuildConfig.EntryPoint = msg.EntryPoint
		m.populateStrategyFieldsFromConfig()
		m.mode = AddServiceModeForm
		return m, nil

	case EntryPointCancelledMsg:
		m.mode = AddServiceModeForm
		return m, nil

	default:
		newEntryPoint, cmd := m.entryPointModel.Update(msg)
		m.entryPointModel = newEntryPoint
		return m, cmd
	}
}

// nextField moves focus to the next field.
func (m EnhancedAddServiceFormModel) nextField() (EnhancedAddServiceFormModel, tea.Cmd) {
	m.blurCurrentField()
	m.focused = (m.focused + 1) % m.totalFields
	m.focusCurrentField()
	return m, nil
}

// prevField moves focus to the previous field.
func (m EnhancedAddServiceFormModel) prevField() (EnhancedAddServiceFormModel, tea.Cmd) {
	m.blurCurrentField()
	m.focused = (m.focused - 1 + m.totalFields) % m.totalFields
	m.focusCurrentField()
	return m, nil
}

// blurCurrentField removes focus from the current field.
func (m *EnhancedAddServiceFormModel) blurCurrentField() {
	switch m.focused {
	case 0:
		m.nameInput.Blur()
	case 1:
		m.gitRepoInput.Blur()
	case 2:
		m.gitRefInput.Blur()
	case 3:
		m.flakeOutputInput.Blur()
	case 4:
		m.flakeURIInput.Blur()
	case 5:
		m.imageInput.Blur()
	case 6, 7:
		// Strategy and build type are not text inputs
	default:
		// Strategy-specific fields
		idx := m.focused - 8
		if idx >= 0 && idx < len(m.strategyFields) {
			m.strategyFields[idx].Blur()
		}
	}
}

// focusCurrentField sets focus on the current field.
func (m *EnhancedAddServiceFormModel) focusCurrentField() {
	switch m.focused {
	case 0:
		m.nameInput.Focus()
	case 1:
		m.gitRepoInput.Focus()
	case 2:
		m.gitRefInput.Focus()
	case 3:
		m.flakeOutputInput.Focus()
	case 4:
		m.flakeURIInput.Focus()
	case 5:
		m.imageInput.Focus()
	case 6, 7:
		// Strategy and build type are not text inputs - no focus needed
	default:
		// Strategy-specific fields
		idx := m.focused - 8
		if idx >= 0 && idx < len(m.strategyFields) {
			m.strategyFields[idx].Focus()
		}
	}
}

// updateFocusedInput updates the currently focused input.
func (m *EnhancedAddServiceFormModel) updateFocusedInput(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch m.focused {
	case 0:
		m.nameInput, cmd = m.nameInput.Update(msg)
	case 1:
		m.gitRepoInput, cmd = m.gitRepoInput.Update(msg)
	case 2:
		m.gitRefInput, cmd = m.gitRefInput.Update(msg)
	case 3:
		m.flakeOutputInput, cmd = m.flakeOutputInput.Update(msg)
	case 4:
		m.flakeURIInput, cmd = m.flakeURIInput.Update(msg)
	case 5:
		m.imageInput, cmd = m.imageInput.Update(msg)
	case 6, 7:
		// Strategy and build type don't need text input updates
	default:
		// Strategy-specific fields
		idx := m.focused - 8
		if idx >= 0 && idx < len(m.strategyFields) {
			m.strategyFields[idx], cmd = m.strategyFields[idx].Update(msg)
		}
	}
	return cmd
}


// buildConfigFromFields creates a BuildConfig from the current form field values.
// Implements Requirement 2.5 - Include BuildStrategy and BuildConfig in request.
func (m *EnhancedAddServiceFormModel) buildConfigFromFields() *api.BuildConfig {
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
			// Store in entry point for dockerfile strategy
			config.EntryPoint = value
		case "Build Context":
			// Store in build command for dockerfile strategy
			config.BuildCommand = value
		case "Flake Output":
			// This is handled separately in the form
		}
	}

	return config
}

// submitForm validates and submits the form.
// Implements Requirement 2.5 - Include BuildStrategy and BuildConfig in request.
func (m EnhancedAddServiceFormModel) submitForm() (EnhancedAddServiceFormModel, tea.Cmd) {
	// Validate required fields
	if err := m.validate(); err != nil {
		m.err = err
		return m, nil
	}

	m.submitted = true

	// Build the config from form fields
	buildConfig := m.buildConfigFromFields()

	return m, func() tea.Msg {
		return EnhancedServiceFormSubmittedMsg{
			AppName:       m.appName,
			Name:          m.nameInput.Value(),
			GitRepo:       m.gitRepoInput.Value(),
			GitRef:        m.gitRefInput.Value(),
			FlakeOutput:   m.flakeOutputInput.Value(),
			FlakeURI:      m.flakeURIInput.Value(),
			Image:         m.imageInput.Value(),
			BuildStrategy: m.formState.BuildStrategy,
			BuildConfig:   buildConfig,
		}
	}
}

// validate validates the form fields.
func (m *EnhancedAddServiceFormModel) validate() error {
	// Name is required
	name := m.nameInput.Value()
	if strings.TrimSpace(name) == "" {
		return &FormValidationError{
			Field:   "Name",
			Message: "is required",
		}
	}

	// Validate name format
	if err := ValidateServiceName(name); err != nil {
		return err
	}

	// At least one source must be provided
	gitRepo := m.gitRepoInput.Value()
	flakeURI := m.flakeURIInput.Value()
	image := m.imageInput.Value()

	if gitRepo == "" && flakeURI == "" && image == "" {
		return &FormValidationError{
			Field:   "Source",
			Message: "at least one source (Git Repo, Flake URI, or Image) is required",
		}
	}

	// Validate git repo if provided
	if gitRepo != "" {
		if err := ValidateGitRepoURL(gitRepo); err != nil {
			return err
		}
	}

	// Validate flake URI if provided
	if flakeURI != "" {
		if err := ValidateFlakeURI(flakeURI); err != nil {
			return err
		}
	}

	// Validate image if provided
	if image != "" {
		if err := ValidateImageRef(image); err != nil {
			return err
		}
	}

	return nil
}

// View renders the enhanced add service form.
func (m EnhancedAddServiceFormModel) View() string {
	// Render based on current mode
	switch m.mode {
	case AddServiceModeStrategySelect:
		return m.strategySelector.View()
	case AddServiceModeBuildTypeSelect:
		return m.renderBuildTypeSelector()
	case AddServiceModeDetection:
		return m.detectionModel.View()
	case AddServiceModePreview:
		return m.previewModel.View()
	case AddServiceModeTemplates:
		return m.templateSelector.View()
	case AddServiceModeEntryPoint:
		return m.entryPointModel.View()
	}

	return m.renderForm()
}

// renderForm renders the main form view.
func (m EnhancedAddServiceFormModel) renderForm() string {
	var b strings.Builder

	// Title
	b.WriteString(m.titleStyle.Render("Add Service - " + m.appName))
	b.WriteString("\n\n")

	// Name field (required)
	m.renderField(&b, 0, "Name *", m.nameInput.View())

	// Source section
	b.WriteString("\n")
	b.WriteString(m.sectionStyle.Render("─── Source (choose one) ───"))
	b.WriteString("\n\n")

	m.renderField(&b, 1, "Git Repo", m.gitRepoInput.View())
	m.renderField(&b, 2, "Git Ref", m.gitRefInput.View())
	m.renderField(&b, 3, "Flake Output", m.flakeOutputInput.View())
	m.renderField(&b, 4, "Flake URI", m.flakeURIInput.View())
	m.renderField(&b, 5, "Image", m.imageInput.View())

	// Build Configuration section
	b.WriteString("\n")
	b.WriteString(m.sectionStyle.Render("─── Build Configuration ───"))
	b.WriteString("\n\n")

	// Strategy field (Requirement 1.1)
	strategyValue := fmt.Sprintf("[%s]", m.formState.BuildStrategy)
	if m.focused == 6 {
		strategyValue = m.focusedStyle.Render(strategyValue + " ▼")
	}
	m.renderField(&b, 6, "Strategy", strategyValue)

	// Build Type field (Requirement 2.6)
	buildTypeValue := fmt.Sprintf("[%s]", m.formState.BuildType)
	if !IsBuildTypeEditable(m.formState.BuildStrategy) {
		// Show as disabled for dockerfile/nixpacks (Requirement 2.8)
		buildTypeValue = m.disabledStyle.Render(buildTypeValue + " (auto)")
	} else if m.focused == 7 {
		buildTypeValue = m.focusedStyle.Render(buildTypeValue + " ▼")
	}
	m.renderField(&b, 7, "Build Type", buildTypeValue)

	// Strategy-specific fields (Requirements 2.1, 2.2, 2.3, 2.4)
	if len(m.strategyFields) > 0 {
		b.WriteString("\n")
		b.WriteString(m.sectionStyle.Render("─── " + string(m.formState.BuildStrategy) + " Options ───"))
		b.WriteString("\n\n")

		for i, field := range m.strategyFields {
			m.renderField(&b, 8+i, m.strategyFieldLabels[i], field.View())
		}
	}

	// Detection warnings
	if m.formState.DetectionResult != nil && len(m.formState.DetectionResult.Warnings) > 0 {
		b.WriteString("\n")
		b.WriteString(m.warningStyle.Render("⚠ Warnings"))
		b.WriteString("\n")
		for _, warning := range m.formState.DetectionResult.Warnings {
			b.WriteString("  • ")
			b.WriteString(m.warningStyle.Render(warning))
			b.WriteString("\n")
		}
	}

	// Error message
	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(m.errorStyle.Render("Error: " + m.err.Error()))
	}

	// Shortcuts (Requirements 14.5, 14.6)
	b.WriteString("\n\n")
	shortcuts := []string{}
	if m.gitRepoInput.Value() != "" {
		shortcuts = append(shortcuts, m.shortcutStyle.Render("[D]")+" Detect")
	}
	if m.formState.BuildStrategy != "" && m.gitRepoInput.Value() != "" {
		shortcuts = append(shortcuts, m.shortcutStyle.Render("[P]")+" Preview")
	}
	shortcuts = append(shortcuts, m.shortcutStyle.Render("[T]")+" Templates")
	b.WriteString(strings.Join(shortcuts, "  "))

	// Help
	b.WriteString("\n\n")
	b.WriteString(m.helpStyle.Render("tab/↓ next • shift+tab/↑ prev • enter submit/select • esc cancel"))

	return m.containerStyle.Render(b.String())
}

// renderField renders a single form field.
func (m *EnhancedAddServiceFormModel) renderField(b *strings.Builder, idx int, label, value string) {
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
// Implements Requirement 2.6 - Show pure-nix and oci options.
func (m EnhancedAddServiceFormModel) renderBuildTypeSelector() string {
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

// IsSubmitted returns true if the form was submitted.
func (m EnhancedAddServiceFormModel) IsSubmitted() bool {
	return m.submitted
}

// IsCancelled returns true if the form was cancelled.
func (m EnhancedAddServiceFormModel) IsCancelled() bool {
	return m.cancelled
}

// GetFormState returns the current form state.
func (m EnhancedAddServiceFormModel) GetFormState() *AddServiceFormState {
	return m.formState
}

// GetMode returns the current form mode.
func (m EnhancedAddServiceFormModel) GetMode() AddServiceFormMode {
	return m.mode
}

// SetMode sets the form mode (for testing).
func (m *EnhancedAddServiceFormModel) SetMode(mode AddServiceFormMode) {
	m.mode = mode
}

// GetFocused returns the currently focused field index.
func (m EnhancedAddServiceFormModel) GetFocused() int {
	return m.focused
}

// SetFocused sets the focused field index (for testing).
func (m *EnhancedAddServiceFormModel) SetFocused(idx int) {
	m.blurCurrentField()
	m.focused = idx
	m.focusCurrentField()
}

// GetNameValue returns the name input value.
func (m EnhancedAddServiceFormModel) GetNameValue() string {
	return m.nameInput.Value()
}

// SetNameValue sets the name input value (for testing).
func (m *EnhancedAddServiceFormModel) SetNameValue(value string) {
	m.nameInput.SetValue(value)
}

// GetGitRepoValue returns the git repo input value.
func (m EnhancedAddServiceFormModel) GetGitRepoValue() string {
	return m.gitRepoInput.Value()
}

// SetGitRepoValue sets the git repo input value (for testing).
func (m *EnhancedAddServiceFormModel) SetGitRepoValue(value string) {
	m.gitRepoInput.SetValue(value)
}

// GetBuildStrategy returns the current build strategy.
func (m EnhancedAddServiceFormModel) GetBuildStrategy() api.BuildStrategy {
	return m.formState.BuildStrategy
}

// SetBuildStrategy sets the build strategy (for testing).
func (m *EnhancedAddServiceFormModel) SetBuildStrategy(strategy api.BuildStrategy) {
	m.formState.BuildStrategy = strategy
	m.formState.BuildType = EnforceBuildType(strategy, m.formState.BuildType)
	m.updateStrategyFields()
}

// GetBuildType returns the current build type.
func (m EnhancedAddServiceFormModel) GetBuildType() api.BuildType {
	return m.formState.BuildType
}

// SetBuildType sets the build type (for testing).
func (m *EnhancedAddServiceFormModel) SetBuildType(buildType api.BuildType) {
	m.formState.BuildType = EnforceBuildType(m.formState.BuildStrategy, buildType)
}

// GetStrategyFieldCount returns the number of strategy-specific fields.
func (m EnhancedAddServiceFormModel) GetStrategyFieldCount() int {
	return len(m.strategyFields)
}

// GetStrategyFieldLabels returns the labels of strategy-specific fields.
func (m EnhancedAddServiceFormModel) GetStrategyFieldLabels() []string {
	return m.strategyFieldLabels
}

// GetError returns any validation error.
func (m EnhancedAddServiceFormModel) GetError() error {
	return m.err
}
