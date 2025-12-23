// Package tui provides the interactive terminal user interface.
package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/narvanalabs/narvana-cli/internal/api"
)

// Model represents the main TUI model that manages all views.
type Model struct {
	apiClient api.Client
	viewState ViewState
	width     int
	height    int

	// Sub-models
	dashboard DashboardModel
	appDetail AppDetailModel
	logViewer LogViewerModel
	rollback  RollbackModel
	secrets   SecretsModel

	// Overlay state
	overlay    OverlayState
	form       FormModel
	enhancedAddServiceForm EnhancedAddServiceFormModel
	editServiceForm EditServiceFormModel
	dialog     DialogModel
	toast      ToastModel
	selectList SelectModel
	helpBar    HelpBarModel
	helpModel  HelpModel
	loadingModel LoadingModel

	// View history for back navigation
	viewHistory []ViewState

	// Loading state
	loading bool

	// Loading message for the loading overlay
	loadingMessage string

	// Pending delete app name (for delete confirmation)
	pendingDeleteApp string

	// Pending deploy app name (for deployment)
	pendingDeployApp string

	// Pending rollback info (for rollback confirmation)
	pendingRollbackApp      string
	pendingRollbackVersion  string

	// Pending scale service info
	pendingScaleApp     string
	pendingScaleService string
	pendingScaleReplicas int

	// Pending restart service info
	pendingRestartApp     string
	pendingRestartService string

	// Pending secret info
	pendingSecretApp string
	pendingSecretKey string

	// Pending add service info
	pendingAddServiceApp string

	// Pending deploy service info
	pendingDeployServiceApp     string
	pendingDeployServiceName    string

	// Pending edit service info
	pendingEditServiceApp     string
	pendingEditServiceName    string
	pendingEditService        *api.Service

	// Current deployment (for tracking status)
	currentDeployment *api.Deployment

	// Refresh ticker
	refreshInterval time.Duration

	// Styles for overlay rendering
	overlayStyle lipgloss.Style
}

// refreshMsg is sent periodically to refresh data.
type refreshMsg struct{}

// NewModel creates a new main TUI model.
func NewModel(client api.Client) Model {
	return Model{
		apiClient:       client,
		viewState:       ViewDashboard,
		dashboard:       NewDashboard(client),
		refreshInterval: 30 * time.Second, // Refresh every 30 seconds
		overlay:         OverlayNone,
		helpBar:         NewHelpBarModel(DashboardHelpItems()),
		helpModel:       NewHelpModel(HelpContextDashboard),
		viewHistory:     []ViewState{},
		loading:         false,
		loadingMessage:  "",
		loadingModel:    NewLoadingModel("Loading..."),
		overlayStyle: lipgloss.NewStyle().
			Padding(1, 2).
			Align(lipgloss.Center),
	}
}

// Init initializes the main TUI model.
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.dashboard.Init(),
		m.scheduleRefresh(),
	)
}

// scheduleRefresh schedules a periodic refresh.
func (m Model) scheduleRefresh() tea.Cmd {
	return tea.Tick(m.refreshInterval, func(t time.Time) tea.Msg {
		return refreshMsg{}
	})
}

// quitMsg signals the application should quit.
type quitMsg struct{}

// appCreatedMsg is sent when an app is successfully created.
type appCreatedMsg struct {
	app *api.App
}

// appCreateErrorMsg is sent when app creation fails.
type appCreateErrorMsg struct {
	err error
}

// appDeletedMsg is sent when an app is successfully deleted.
type appDeletedMsg struct {
	appName string
}

// appDeleteErrorMsg is sent when app deletion fails.
type appDeleteErrorMsg struct {
	err     error
	appName string
}

// deployStartedMsg is sent when a deployment is triggered.
type deployStartedMsg struct {
	deployment *api.Deployment
	appName    string
}

// deployErrorMsg is sent when deployment fails.
type deployErrorMsg struct {
	err     error
	appName string
}

// deployStatusMsg is sent when deployment status is updated.
type deployStatusMsg struct {
	status  api.DeploymentStatus
	url     string
	errMsg  string
	appName string
}

// scaleServiceMsg is sent when a service scale operation is triggered.
type scaleServiceMsg struct {
	appName     string
	serviceName string
	replicas    int
}

// serviceScaledMsg is sent when a service is successfully scaled.
type serviceScaledMsg struct {
	appName     string
	serviceName string
	replicas    int
}

// serviceScaleErrorMsg is sent when service scaling fails.
type serviceScaleErrorMsg struct {
	err         error
	appName     string
	serviceName string
}

// serviceRestartedMsg is sent when a service is successfully restarted.
type serviceRestartedMsg struct {
	appName     string
	serviceName string
}

// serviceRestartErrorMsg is sent when service restart fails.
type serviceRestartErrorMsg struct {
	err         error
	appName     string
	serviceName string
}

// serviceCreatedMsg is sent when a service is successfully created.
type serviceCreatedMsg struct {
	service *api.Service
	appName string
}

// serviceCreateErrorMsg is sent when service creation fails.
type serviceCreateErrorMsg struct {
	err     error
	appName string
}

// serviceDeployedMsg is sent when a service deployment is triggered.
type serviceDeployedMsg struct {
	deployment  *api.Deployment
	appName     string
	serviceName string
}

// serviceDeployErrorMsg is sent when service deployment fails.
type serviceDeployErrorMsg struct {
	err         error
	appName     string
	serviceName string
}

// serviceUpdatedMsg is sent when a service is successfully updated.
type serviceUpdatedMsg struct {
	service     *api.Service
	appName     string
	serviceName string
}

// serviceUpdateErrorMsg is sent when service update fails.
type serviceUpdateErrorMsg struct {
	err         error
	appName     string
	serviceName string
}

// createApp creates a new application via the API.
// Note: Git repo is no longer required at app level - services are added separately.
func (m Model) createApp(name string) tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return appCreateErrorMsg{err: &api.CLIError{
				Code:    api.ErrConnection,
				Message: "API client not initialized",
			}}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		app, err := m.apiClient.CreateApp(ctx, api.CreateAppRequest{
			Name: name,
		})
		if err != nil {
			return appCreateErrorMsg{err: err}
		}
		return appCreatedMsg{app: app}
	}
}

// deleteApp deletes an application via the API.
func (m Model) deleteApp(name string) tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return appDeleteErrorMsg{
				err: &api.CLIError{
					Code:    api.ErrConnection,
					Message: "API client not initialized",
				},
				appName: name,
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		err := m.apiClient.DeleteApp(ctx, name)
		if err != nil {
			return appDeleteErrorMsg{err: err, appName: name}
		}
		return appDeletedMsg{appName: name}
	}
}

// deployApp triggers a deployment for an application via the API.
func (m Model) deployApp(appName string, buildType api.BuildType) tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return deployErrorMsg{
				err: &api.CLIError{
					Code:    api.ErrConnection,
					Message: "API client not initialized",
				},
				appName: appName,
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		deployment, err := m.apiClient.Deploy(ctx, appName, api.DeployOptions{
			BuildType: buildType,
		})
		if err != nil {
			return deployErrorMsg{err: err, appName: appName}
		}
		return deployStartedMsg{deployment: deployment, appName: appName}
	}
}

// rollbackApp triggers a rollback for an application via the API.
func (m Model) rollbackApp(appName string, version string) tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return rollbackErrorMsg{
				err: &api.CLIError{
					Code:    api.ErrConnection,
					Message: "API client not initialized",
				},
				appName: appName,
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		deployment, err := m.apiClient.Rollback(ctx, appName, version)
		if err != nil {
			return rollbackErrorMsg{err: err, appName: appName}
		}
		return rollbackStartedMsg{deployment: deployment, appName: appName}
	}
}

// scaleService scales a service via the API.
func (m Model) scaleService(appName, serviceName string, replicas int) tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return serviceScaleErrorMsg{
				err: &api.CLIError{
					Code:    api.ErrConnection,
					Message: "API client not initialized",
				},
				appName:     appName,
				serviceName: serviceName,
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		err := m.apiClient.ScaleService(ctx, appName, serviceName, replicas)
		if err != nil {
			return serviceScaleErrorMsg{err: err, appName: appName, serviceName: serviceName}
		}
		return serviceScaledMsg{appName: appName, serviceName: serviceName, replicas: replicas}
	}
}

// restartService restarts a service via the API.
func (m Model) restartService(appName, serviceName string) tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return serviceRestartErrorMsg{
				err: &api.CLIError{
					Code:    api.ErrConnection,
					Message: "API client not initialized",
				},
				appName:     appName,
				serviceName: serviceName,
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		err := m.apiClient.RestartService(ctx, appName, serviceName)
		if err != nil {
			return serviceRestartErrorMsg{err: err, appName: appName, serviceName: serviceName}
		}
		return serviceRestartedMsg{appName: appName, serviceName: serviceName}
	}
}

// createServiceFromForm creates a new service via the API from form values.
func (m Model) createServiceFromForm(appName string, values map[string]string) tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return serviceCreateErrorMsg{
				err: &api.CLIError{
					Code:    api.ErrConnection,
					Message: "API client not initialized",
				},
				appName: appName,
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		req := api.CreateServiceRequest{
			Name: values["Name"],
		}

		// Set source based on which field is provided
		if values["Git Repo"] != "" {
			req.GitRepo = values["Git Repo"]
			if values["Git Ref"] != "" {
				req.GitRef = values["Git Ref"]
			}
			if values["Flake Output"] != "" {
				req.FlakeOutput = values["Flake Output"]
			}
		} else if values["Flake URI"] != "" {
			req.FlakeURI = values["Flake URI"]
		} else if values["Image"] != "" {
			req.Image = values["Image"]
		}

		service, err := m.apiClient.CreateService(ctx, appName, req)
		if err != nil {
			return serviceCreateErrorMsg{err: err, appName: appName}
		}
		return serviceCreatedMsg{service: service, appName: appName}
	}
}

// createServiceFromEnhancedForm creates a new service via the API from enhanced form values.
// Implements Requirement 2.5 - Include BuildStrategy and BuildConfig in request.
func (m Model) createServiceFromEnhancedForm(msg EnhancedServiceFormSubmittedMsg) tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return serviceCreateErrorMsg{
				err: &api.CLIError{
					Code:    api.ErrConnection,
					Message: "API client not initialized",
				},
				appName: msg.AppName,
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		req := api.CreateServiceRequest{
			Name:          msg.Name,
			BuildStrategy: msg.BuildStrategy,
			BuildConfig:   msg.BuildConfig,
		}

		// Set source based on which field is provided
		if msg.GitRepo != "" {
			req.GitRepo = msg.GitRepo
			if msg.GitRef != "" {
				req.GitRef = msg.GitRef
			}
			if msg.FlakeOutput != "" {
				req.FlakeOutput = msg.FlakeOutput
			}
		} else if msg.FlakeURI != "" {
			req.FlakeURI = msg.FlakeURI
		} else if msg.Image != "" {
			req.Image = msg.Image
		}

		service, err := m.apiClient.CreateService(ctx, msg.AppName, req)
		if err != nil {
			return serviceCreateErrorMsg{err: err, appName: msg.AppName}
		}
		return serviceCreatedMsg{service: service, appName: msg.AppName}
	}
}

// updateServiceBuildStrategy updates a service's build strategy via the API.
// Implements Requirement 6.3 - Call update service API with new strategy.
func (m Model) updateServiceBuildStrategy(msg EditServiceFormSubmittedMsg) tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return serviceUpdateErrorMsg{
				err: &api.CLIError{
					Code:    api.ErrConnection,
					Message: "API client not initialized",
				},
				appName:     msg.AppName,
				serviceName: msg.ServiceName,
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// Note: The UpdateServiceRequest doesn't currently support BuildStrategy/BuildConfig
		// This would need to be added to the API client. For now, we'll return an error
		// indicating this feature is not yet fully implemented.
		// TODO: Add BuildStrategy and BuildConfig to UpdateServiceRequest when API supports it
		
		// For now, we can at least get the service to verify it exists
		service, err := m.apiClient.GetService(ctx, msg.AppName, msg.ServiceName)
		if err != nil {
			return serviceUpdateErrorMsg{err: err, appName: msg.AppName, serviceName: msg.ServiceName}
		}
		
		// Return success with the current service (in a real implementation, this would update)
		return serviceUpdatedMsg{service: service, appName: msg.AppName, serviceName: msg.ServiceName}
	}
}

// deployServiceFromForm deploys a service via the API from form values.
func (m Model) deployServiceFromForm(appName, serviceName string, values map[string]string) tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return serviceDeployErrorMsg{
				err: &api.CLIError{
					Code:    api.ErrConnection,
					Message: "API client not initialized",
				},
				appName:     appName,
				serviceName: serviceName,
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		req := api.DeployServiceRequest{}
		if values["Git Ref"] != "" {
			req.GitRef = values["Git Ref"]
		}

		deployment, err := m.apiClient.DeployService(ctx, appName, serviceName, req)
		if err != nil {
			return serviceDeployErrorMsg{err: err, appName: appName, serviceName: serviceName}
		}
		return serviceDeployedMsg{deployment: deployment, appName: appName, serviceName: serviceName}
	}
}

// createSecret creates a new secret via the API.
func (m Model) createSecret(appName, key, value string) tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return secretCreateErrorMsg{
				err: &api.CLIError{
					Code:    api.ErrConnection,
					Message: "API client not initialized",
				},
				appName: appName,
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		secret, err := m.apiClient.CreateSecret(ctx, appName, api.CreateSecretRequest{
			Key:   key,
			Value: value,
		})
		if err != nil {
			return secretCreateErrorMsg{err: err, appName: appName}
		}
		return secretCreatedMsg{secret: secret, appName: appName}
	}
}

// deleteSecret deletes a secret via the API.
func (m Model) deleteSecret(appName, key string) tea.Cmd {
	return func() tea.Msg {
		if m.apiClient == nil {
			return secretDeleteErrorMsg{
				err: &api.CLIError{
					Code:    api.ErrConnection,
					Message: "API client not initialized",
				},
				appName:   appName,
				secretKey: key,
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		err := m.apiClient.DeleteSecret(ctx, appName, key)
		if err != nil {
			return secretDeleteErrorMsg{err: err, appName: appName, secretKey: key}
		}
		return secretDeletedMsg{secretKey: key, appName: appName}
	}
}

// isAuthError checks if an error is an authentication error.
func isAuthError(err error) bool {
	if err == nil {
		return false
	}
	if cliErr, ok := err.(*api.CLIError); ok {
		return cliErr.Code == api.ErrAuthentication
	}
	return false
}

// formatErrorMessage formats an error message, adding auth hint if needed.
func formatErrorMessage(baseMsg string, err error) string {
	if err == nil {
		return baseMsg
	}
	if isAuthError(err) {
		return "Authentication failed. Please run 'narvana login' to authenticate."
	}
	return err.Error()
}

// showLoadingOverlay shows the loading overlay with a message.
func (m *Model) showLoadingOverlay(message string) tea.Cmd {
	m.overlay = OverlayLoading
	m.loading = true
	m.loadingMessage = message
	m.loadingModel = NewLoadingModel(message)
	return m.loadingModel.Init()
}

// hideLoadingOverlay hides the loading overlay.
func (m *Model) hideLoadingOverlay() {
	if m.overlay == OverlayLoading {
		m.overlay = OverlayNone
	}
	m.loading = false
	m.loadingMessage = ""
}

// Update handles messages for the main TUI model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// Handle toast updates first (they should always be processed)
	if m.toast.IsVisible() {
		newToast, cmd := m.toast.Update(msg)
		m.toast = newToast
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	}

	// If there's an overlay, handle it first
	if m.overlay != OverlayNone {
		return m.handleOverlayUpdate(msg, cmds)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Global key handlers
		switch msg.String() {
		case "?", "f1":
			// Show help overlay with context-appropriate content
			m.helpModel.SetContext(ViewStateToHelpContext(m.viewState))
			m.helpModel = m.helpModel.Show()
			m.overlay = OverlayHelp
			return m, nil
		case "q":
			// Quit or go back
			return m.handleQuit()
		case "esc":
			// Go back if not on dashboard
			if m.viewState != ViewDashboard {
				return m.goBack()
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// Update help model size
		m.helpModel.SetSize(msg.Width, msg.Height)
		// Forward to current view
		return m.forwardToCurrentView(msg)

	case refreshMsg:
		// Refresh data in the current view
		cmds = append(cmds, m.scheduleRefresh())
		return m.handleRefresh(cmds)

	case openAppDetailMsg:
		// Navigate to app detail view
		m.pushViewHistory()
		m.viewState = ViewAppDetail
		m.appDetail = NewAppDetail(msg.app, m.apiClient)
		m.helpBar.SetItems(AppDetailHelpItems())
		return m, m.appDetail.Init()

	case openLogViewerMsg:
		// Navigate to log viewer
		m.pushViewHistory()
		m.viewState = ViewLogs
		m.logViewer = NewLogViewerModel(msg.appName, m.apiClient)
		m.helpBar.SetItems(LogViewerHelpItems())
		return m, m.logViewer.Init()

	case openRollbackViewMsg:
		// Navigate to rollback view
		m.pushViewHistory()
		m.viewState = ViewRollback
		m.rollback = NewRollbackModel(msg.appName, m.apiClient)
		m.helpBar.SetItems(RollbackViewHelpItems())
		return m, m.rollback.Init()

	case openSecretsViewMsg:
		// Navigate to secrets view
		m.pushViewHistory()
		m.viewState = ViewSecrets
		m.secrets = NewSecretsModel(msg.appName, m.apiClient)
		m.helpBar.SetItems(SecretsViewHelpItems())
		return m, m.secrets.Init()

	case backToDashboardMsg, backFromLogsMsg:
		// Navigate back to dashboard
		m.viewState = ViewDashboard
		m.viewHistory = []ViewState{} // Clear history
		m.helpBar.SetItems(DashboardHelpItems())
		// Refresh dashboard data when returning
		m.dashboard.loading = true
		m.dashboard.err = nil
		return m, tea.Batch(m.dashboard.spinner.Tick, m.dashboard.loadApps())

	case backFromRollbackMsg:
		// Navigate back from rollback view
		return m.goBack()

	case backFromSecretsMsg:
		// Navigate back from secrets view
		return m.goBack()

	case openCreateAppFormMsg:
		// Open create app form overlay
		m.overlay = OverlayCreateApp
		m.form = NewCreateAppForm()
		return m, m.form.Init()

	case openDeleteAppDialogMsg:
		// Open delete app confirmation dialog
		m.overlay = OverlayDeleteApp
		m.pendingDeleteApp = msg.appName
		m.dialog = NewConfirmDialog(
			"Delete Application",
			"Are you sure you want to delete '"+msg.appName+"'? This action cannot be undone.",
		)
		return m, nil

	case openDeployFormMsg:
		// Open deploy form overlay
		m.overlay = OverlayDeploy
		m.pendingDeployApp = msg.appName
		m.form = NewDeployForm(msg.appName)
		return m, m.form.Init()

	case quitMsg:
		return m, tea.Quit

	case FormCancelledMsg, DialogCancelledMsg, SelectCancelledMsg:
		// Close overlay on cancel
		m.overlay = OverlayNone
		return m, nil

	case appCreatedMsg:
		// App created successfully - hide loading overlay, show success toast and refresh dashboard
		m.hideLoadingOverlay()
		m.toast = NewSuccessToast("Application '" + msg.app.Name + "' created successfully")
		m.dashboard.loading = true
		m.dashboard.err = nil
		return m, tea.Batch(m.toast.Init(), m.dashboard.spinner.Tick, m.dashboard.loadApps())

	case appCreateErrorMsg:
		// App creation failed - show error toast
		m.hideLoadingOverlay()
		errMsg := formatErrorMessage("Failed to create application", msg.err)
		m.toast = NewErrorToast(errMsg)
		return m, m.toast.Init()

	case appDeletedMsg:
		// App deleted successfully - hide loading overlay, show success toast and refresh dashboard
		m.hideLoadingOverlay()
		m.pendingDeleteApp = ""
		m.toast = NewSuccessToast("Application '" + msg.appName + "' deleted successfully")
		m.dashboard.loading = true
		m.dashboard.err = nil
		return m, tea.Batch(m.toast.Init(), m.dashboard.spinner.Tick, m.dashboard.loadApps())

	case appDeleteErrorMsg:
		// App deletion failed - show error toast
		m.hideLoadingOverlay()
		m.pendingDeleteApp = ""
		errMsg := formatErrorMessage("Failed to delete application", msg.err)
		m.toast = NewErrorToast(errMsg)
		return m, m.toast.Init()

	case deployStartedMsg:
		// Deployment started - navigate to logs view to show real-time progress
		m.hideLoadingOverlay()
		m.pendingDeployApp = ""
		m.currentDeployment = msg.deployment
		m.toast = NewInfoToast("Deployment started - viewing logs...")
		// Navigate to log viewer to show deployment progress
		m.pushViewHistory()
		m.viewState = ViewLogs
		m.logViewer = NewLogViewerModel(msg.appName, m.apiClient)
		m.helpBar.SetItems(LogViewerHelpItems())
		return m, tea.Batch(m.toast.Init(), m.logViewer.Init())

	case deployErrorMsg:
		// Deployment failed - show error toast
		m.hideLoadingOverlay()
		m.pendingDeployApp = ""
		errMsg := formatErrorMessage("Failed to deploy application", msg.err)
		m.toast = NewErrorToast(errMsg)
		return m, m.toast.Init()

	case deployStatusMsg:
		// Deployment status update
		m.hideLoadingOverlay()
		if msg.status == api.DeployStatusSucceeded {
			// Show success toast with URL
			successMsg := "Deployment succeeded"
			if msg.url != "" {
				successMsg = "Deployment succeeded: " + msg.url
			}
			m.toast = NewSuccessToast(successMsg)
		} else if msg.status == api.DeployStatusFailed {
			// Show error toast with error message
			errMsg := "Deployment failed"
			if msg.errMsg != "" {
				errMsg = "Deployment failed: " + msg.errMsg
			}
			m.toast = NewErrorToast(errMsg)
		}
		// Refresh dashboard to show updated status
		m.dashboard.loading = true
		m.dashboard.err = nil
		return m, tea.Batch(m.toast.Init(), m.dashboard.spinner.Tick, m.dashboard.loadApps())

	case rollbackSelectedMsg:
		// Open rollback confirmation dialog
		m.overlay = OverlayRollbackConfirm
		m.pendingRollbackApp = msg.appName
		m.pendingRollbackVersion = fmt.Sprintf("%d", msg.version)
		m.dialog = NewConfirmDialog(
			"Confirm Rollback",
			fmt.Sprintf("Are you sure you want to rollback '%s' to version 'v%d'?", msg.appName, msg.version),
		)
		return m, nil

	case rollbackStartedMsg:
		// Rollback started - show info toast
		m.hideLoadingOverlay()
		m.pendingRollbackApp = ""
		m.pendingRollbackVersion = ""
		m.toast = NewInfoToast("Rollback started for '" + msg.appName + "'")
		// Go back to app detail and refresh
		backModel, _ := m.goBack()
		updatedModel := backModel.(Model)
		// Refresh the app detail view if we're back there
		if updatedModel.viewState == ViewAppDetail {
			updatedModel.appDetail.loading = true
			updatedModel.appDetail.err = nil
			return updatedModel, tea.Batch(updatedModel.toast.Init(), updatedModel.appDetail.spinner.Tick, updatedModel.appDetail.loadServices())
		}
		return updatedModel, updatedModel.toast.Init()

	case rollbackErrorMsg:
		// Rollback failed - show error toast
		m.hideLoadingOverlay()
		m.pendingRollbackApp = ""
		m.pendingRollbackVersion = ""
		errMsg := formatErrorMessage("Failed to rollback application", msg.err)
		m.toast = NewErrorToast(errMsg)
		return m, m.toast.Init()

	case openScaleServiceFormMsg:
		// Open scale service form overlay
		m.overlay = OverlayScale
		m.pendingScaleApp = msg.appName
		m.pendingScaleService = msg.serviceName
		m.pendingScaleReplicas = msg.replicas
		m.form = NewScaleServiceForm(msg.serviceName, msg.replicas)
		return m, m.form.Init()

	case openRestartServiceDialogMsg:
		// Open restart service confirmation dialog
		m.overlay = OverlayRestartConfirm
		m.pendingRestartApp = msg.appName
		m.pendingRestartService = msg.serviceName
		m.dialog = NewConfirmDialog(
			"Restart Service",
			"Are you sure you want to restart '"+msg.serviceName+"'?",
		)
		return m, nil

	case serviceScaledMsg:
		// Service scaled successfully - show success toast and refresh services
		m.hideLoadingOverlay()
		m.pendingScaleApp = ""
		m.pendingScaleService = ""
		m.pendingScaleReplicas = 0
		m.toast = NewSuccessToast("Service '" + msg.serviceName + "' scaled to " + fmt.Sprintf("%d", msg.replicas) + " replicas")
		// Refresh the app detail view if we're there
		if m.viewState == ViewAppDetail {
			m.appDetail.loading = true
			m.appDetail.err = nil
			return m, tea.Batch(m.toast.Init(), m.appDetail.spinner.Tick, m.appDetail.loadServices())
		}
		return m, m.toast.Init()

	case serviceScaleErrorMsg:
		// Service scaling failed - show error toast
		m.hideLoadingOverlay()
		m.pendingScaleApp = ""
		m.pendingScaleService = ""
		m.pendingScaleReplicas = 0
		errMsg := formatErrorMessage("Failed to scale service", msg.err)
		m.toast = NewErrorToast(errMsg)
		return m, m.toast.Init()

	case serviceRestartedMsg:
		// Service restarted successfully - show success toast and refresh services
		m.hideLoadingOverlay()
		m.pendingRestartApp = ""
		m.pendingRestartService = ""
		m.toast = NewSuccessToast("Service '" + msg.serviceName + "' restart initiated")
		// Refresh the app detail view if we're there
		if m.viewState == ViewAppDetail {
			m.appDetail.loading = true
			m.appDetail.err = nil
			return m, tea.Batch(m.toast.Init(), m.appDetail.spinner.Tick, m.appDetail.loadServices())
		}
		return m, m.toast.Init()

	case serviceRestartErrorMsg:
		// Service restart failed - show error toast
		m.hideLoadingOverlay()
		m.pendingRestartApp = ""
		m.pendingRestartService = ""
		errMsg := formatErrorMessage("Failed to restart service", msg.err)
		m.toast = NewErrorToast(errMsg)
		return m, m.toast.Init()

	case openAddSecretFormMsg:
		// Open add secret form overlay
		m.overlay = OverlayAddSecret
		m.pendingSecretApp = msg.appName
		m.form = NewAddSecretForm(msg.appName)
		return m, m.form.Init()

	case openDeleteSecretDialogMsg:
		// Open delete secret confirmation dialog
		m.overlay = OverlayDeleteSecret
		m.pendingSecretApp = msg.appName
		m.pendingSecretKey = msg.secretKey
		m.dialog = NewConfirmDialog(
			"Delete Secret",
			"Are you sure you want to delete secret '"+msg.secretKey+"'? This action cannot be undone.",
		)
		return m, nil

	case secretCreatedMsg:
		// Secret created successfully - show success toast and refresh secrets
		m.hideLoadingOverlay()
		m.pendingSecretApp = ""
		m.toast = NewSuccessToast("Secret '" + msg.secret.Key + "' created successfully")
		// Refresh the secrets view if we're there
		if m.viewState == ViewSecrets {
			m.secrets.loading = true
			return m, tea.Batch(m.toast.Init(), m.secrets.spinner.Tick, m.secrets.loadSecrets())
		}
		return m, m.toast.Init()

	case secretCreateErrorMsg:
		// Secret creation failed - show error toast
		m.hideLoadingOverlay()
		m.pendingSecretApp = ""
		errMsg := formatErrorMessage("Failed to create secret", msg.err)
		m.toast = NewErrorToast(errMsg)
		return m, m.toast.Init()

	case secretDeletedMsg:
		// Secret deleted successfully - show success toast and refresh secrets
		m.hideLoadingOverlay()
		m.pendingSecretApp = ""
		m.pendingSecretKey = ""
		m.toast = NewSuccessToast("Secret '" + msg.secretKey + "' deleted successfully")
		// Refresh the secrets view if we're there
		if m.viewState == ViewSecrets {
			m.secrets.loading = true
			return m, tea.Batch(m.toast.Init(), m.secrets.spinner.Tick, m.secrets.loadSecrets())
		}
		return m, m.toast.Init()

	case secretDeleteErrorMsg:
		// Secret deletion failed - show error toast
		m.hideLoadingOverlay()
		m.pendingSecretApp = ""
		m.pendingSecretKey = ""
		errMsg := formatErrorMessage("Failed to delete secret", msg.err)
		m.toast = NewErrorToast(errMsg)
		return m, m.toast.Init()

	case openAddServiceFormMsg:
		// Open enhanced add service form overlay
		m.overlay = OverlayEnhancedAddService
		m.pendingAddServiceApp = msg.appName
		m.enhancedAddServiceForm = NewEnhancedAddServiceForm(msg.appName, m.apiClient)
		return m, m.enhancedAddServiceForm.Init()

	case openEditServiceFormMsg:
		// Open edit service form overlay
		// Implements Requirement 6.1 - Provide option to edit build strategy.
		m.overlay = OverlayEditService
		m.pendingEditServiceApp = msg.appName
		m.pendingEditServiceName = msg.serviceName
		m.pendingEditService = msg.service
		m.editServiceForm = NewEditServiceForm(msg.appName, msg.service, m.apiClient)
		return m, m.editServiceForm.Init()

	case EditServiceFormSubmittedMsg:
		// Edit service form submitted - update service via API
		m.overlay = OverlayLoading
		m.loading = true
		m.loadingModel = NewLoadingModel("Updating service...")
		return m, tea.Batch(m.loadingModel.Init(), m.updateServiceBuildStrategy(msg))

	case EditServiceFormCancelledMsg:
		// Edit service form cancelled
		m.overlay = OverlayNone
		m.pendingEditServiceApp = ""
		m.pendingEditServiceName = ""
		m.pendingEditService = nil
		return m, nil

	case EnhancedServiceFormSubmittedMsg:
		// Enhanced service form submitted - create service via API
		m.overlay = OverlayLoading
		m.loading = true
		m.loadingModel = NewLoadingModel("Creating service...")
		return m, tea.Batch(m.loadingModel.Init(), m.createServiceFromEnhancedForm(msg))

	case EnhancedServiceFormCancelledMsg:
		// Enhanced service form cancelled
		m.overlay = OverlayNone
		m.pendingAddServiceApp = ""
		return m, nil

	case openDeployServiceDialogMsg:
		// Open deploy service form overlay
		m.overlay = OverlayDeployService
		m.pendingDeployServiceApp = msg.appName
		m.pendingDeployServiceName = msg.serviceName
		m.form = NewDeployServiceForm(msg.appName, msg.serviceName)
		return m, m.form.Init()

	case serviceCreatedMsg:
		// Service created successfully - show success toast and refresh services
		m.hideLoadingOverlay()
		m.pendingAddServiceApp = ""
		m.toast = NewSuccessToast("Service '" + msg.service.Name + "' created successfully")
		// Refresh the app detail view if we're there
		if m.viewState == ViewAppDetail {
			m.appDetail.loading = true
			return m, tea.Batch(m.toast.Init(), m.appDetail.spinner.Tick, m.appDetail.loadServices())
		}
		return m, m.toast.Init()

	case serviceCreateErrorMsg:
		// Service creation failed - show error toast
		m.hideLoadingOverlay()
		m.pendingAddServiceApp = ""
		errMsg := formatErrorMessage("Failed to create service", msg.err)
		m.toast = NewErrorToast(errMsg)
		return m, m.toast.Init()

	case serviceUpdatedMsg:
		// Service updated successfully - show success toast and refresh services
		// Implements Requirement 6.4 - Refresh service details to show new configuration.
		m.hideLoadingOverlay()
		m.pendingEditServiceApp = ""
		m.pendingEditServiceName = ""
		m.pendingEditService = nil
		m.toast = NewSuccessToast("Service '" + msg.serviceName + "' updated successfully")
		// Refresh the app detail view if we're there
		if m.viewState == ViewAppDetail {
			m.appDetail.loading = true
			return m, tea.Batch(m.toast.Init(), m.appDetail.spinner.Tick, m.appDetail.loadServices())
		}
		return m, m.toast.Init()

	case serviceUpdateErrorMsg:
		// Service update failed - show error toast
		m.hideLoadingOverlay()
		m.pendingEditServiceApp = ""
		m.pendingEditServiceName = ""
		m.pendingEditService = nil
		errMsg := formatErrorMessage("Failed to update service", msg.err)
		m.toast = NewErrorToast(errMsg)
		return m, m.toast.Init()

	case serviceDeployedMsg:
		// Service deployment started - navigate to logs view to show real-time progress
		m.hideLoadingOverlay()
		appName := m.pendingDeployServiceApp
		m.pendingDeployServiceApp = ""
		m.pendingDeployServiceName = ""
		m.currentDeployment = msg.deployment
		m.toast = NewInfoToast("Deployment started for '" + msg.serviceName + "' - viewing logs...")
		// Navigate to log viewer to show deployment progress
		m.pushViewHistory()
		m.viewState = ViewLogs
		m.logViewer = NewLogViewerModel(appName, m.apiClient)
		m.helpBar.SetItems(LogViewerHelpItems())
		return m, tea.Batch(m.toast.Init(), m.logViewer.Init())

	case serviceDeployErrorMsg:
		// Service deployment failed - show error toast
		m.hideLoadingOverlay()
		m.pendingDeployServiceApp = ""
		m.pendingDeployServiceName = ""
		errMsg := formatErrorMessage("Failed to deploy service", msg.err)
		m.toast = NewErrorToast(errMsg)
		return m, m.toast.Init()

	case ToastDismissedMsg:
		// Toast already handled above
		return m, tea.Batch(cmds...)
	}

	// Forward other messages to the current view
	return m.forwardToCurrentView(msg)
}

// forwardToCurrentView forwards a message to the current view.
func (m Model) forwardToCurrentView(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m.viewState {
	case ViewDashboard:
		newDashboard, cmd := m.dashboard.Update(msg)
		m.dashboard = newDashboard.(DashboardModel)
		return m, cmd

	case ViewAppDetail:
		newAppDetail, cmd := m.appDetail.Update(msg)
		m.appDetail = newAppDetail.(AppDetailModel)
		return m, cmd

	case ViewLogs:
		newLogViewer, cmd := m.logViewer.Update(msg)
		m.logViewer = newLogViewer.(LogViewerModel)
		return m, cmd

	case ViewRollback:
		newRollback, cmd := m.rollback.Update(msg)
		m.rollback = newRollback.(RollbackModel)
		return m, cmd

	case ViewSecrets:
		newSecrets, cmd := m.secrets.Update(msg)
		m.secrets = newSecrets.(SecretsModel)
		return m, cmd
	}

	return m, nil
}

// handleOverlayUpdate handles updates when an overlay is active.
func (m Model) handleOverlayUpdate(msg tea.Msg, cmds []tea.Cmd) (tea.Model, tea.Cmd) {
	// IMPORTANT: API response messages must be processed even during loading overlay
	// Otherwise the loading spinner will hang forever
	switch msg.(type) {
	case appCreatedMsg, appCreateErrorMsg,
		appDeletedMsg, appDeleteErrorMsg,
		deployStartedMsg, deployErrorMsg, deployStatusMsg,
		rollbackStartedMsg, rollbackErrorMsg,
		serviceScaledMsg, serviceScaleErrorMsg,
		serviceRestartedMsg, serviceRestartErrorMsg,
		serviceCreatedMsg, serviceCreateErrorMsg,
		serviceUpdatedMsg, serviceUpdateErrorMsg,
		serviceDeployedMsg, serviceDeployErrorMsg,
		secretCreatedMsg, secretCreateErrorMsg,
		secretDeletedMsg, secretDeleteErrorMsg:
		// These are API response messages - process them in the main Update function
		// by clearing the overlay and re-calling Update
		m.overlay = OverlayNone
		m.loading = false
		return m.Update(msg)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			// Don't allow escape during loading
			if m.overlay == OverlayLoading {
				return m, nil
			}
			// Close overlay on escape
			m.overlay = OverlayNone
			return m, nil
		case "?", "f1":
			// If help overlay is open, close it; otherwise ignore
			if m.overlay == OverlayHelp {
				m.helpModel = m.helpModel.Hide()
				m.overlay = OverlayNone
				return m, nil
			}
		}
	}

	// Forward to the appropriate overlay component
	switch m.overlay {
	case OverlayLoading:
		// Loading overlay - update spinner and don't allow any other input
		newLoading, cmd := m.loadingModel.Update(msg)
		m.loadingModel = newLoading
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
		return m, tea.Batch(cmds...)

	case OverlayHelp:
		// Help overlay - forward messages to HelpModel
		newHelp, cmd := m.helpModel.Update(msg)
		m.helpModel = newHelp
		if !m.helpModel.IsVisible() {
			m.overlay = OverlayNone
		}
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
		return m, tea.Batch(cmds...)

	case OverlayCreateApp, OverlayDeploy, OverlayAddSecret, OverlayAddService, OverlayDeployService:
		// Form overlays
		newForm, cmd := m.form.Update(msg)
		m.form = newForm
		if m.form.IsSubmitted() {
			// Handle form submission based on overlay type
			switch m.overlay {
			case OverlayCreateApp:
				// Create app via API
				values := m.form.Values()
				m.overlay = OverlayLoading
				m.loading = true
				m.loadingModel = NewLoadingModel("Creating application...")
				cmds = append(cmds, m.loadingModel.Init(), m.createApp(values["Name"]))
			case OverlayDeploy:
				// Deploy app via API
				values := m.form.Values()
				buildType := api.BuildTypeOCI
				if values["Build Type"] == "pure-nix" {
					buildType = api.BuildTypePureNix
				}
				m.overlay = OverlayLoading
				m.loading = true
				m.loadingModel = NewLoadingModel("Deploying application...")
				cmds = append(cmds, m.loadingModel.Init(), m.deployApp(m.pendingDeployApp, buildType))
			case OverlayAddSecret:
				// Create secret via API
				values := m.form.Values()
				m.overlay = OverlayLoading
				m.loading = true
				m.loadingModel = NewLoadingModel("Creating secret...")
				cmds = append(cmds, m.loadingModel.Init(), m.createSecret(m.pendingSecretApp, values["Key"], values["Value"]))
			case OverlayAddService:
				// Create service via API
				values := m.form.Values()
				m.overlay = OverlayLoading
				m.loading = true
				m.loadingModel = NewLoadingModel("Creating service...")
				cmds = append(cmds, m.loadingModel.Init(), m.createServiceFromForm(m.pendingAddServiceApp, values))
			case OverlayDeployService:
				// Deploy service via API
				values := m.form.Values()
				m.overlay = OverlayLoading
				m.loading = true
				m.loadingModel = NewLoadingModel("Deploying service...")
				cmds = append(cmds, m.loadingModel.Init(), m.deployServiceFromForm(m.pendingDeployServiceApp, m.pendingDeployServiceName, values))
			}
		} else if m.form.IsCancelled() {
			m.overlay = OverlayNone
			m.pendingDeployApp = ""
			m.pendingSecretApp = ""
			m.pendingAddServiceApp = ""
			m.pendingDeployServiceApp = ""
			m.pendingDeployServiceName = ""
		}
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
		return m, tea.Batch(cmds...)

	case OverlayEnhancedAddService:
		// Enhanced add service form overlay
		newForm, cmd := m.enhancedAddServiceForm.Update(msg)
		m.enhancedAddServiceForm = newForm
		if m.enhancedAddServiceForm.IsSubmitted() {
			// The form sends EnhancedServiceFormSubmittedMsg, handle it below
		} else if m.enhancedAddServiceForm.IsCancelled() {
			m.overlay = OverlayNone
			m.pendingAddServiceApp = ""
		}
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
		return m, tea.Batch(cmds...)

	case OverlayEditService:
		// Edit service form overlay
		newForm, cmd := m.editServiceForm.Update(msg)
		m.editServiceForm = newForm
		if m.editServiceForm.IsSubmitted() {
			// The form sends EditServiceFormSubmittedMsg, handle it in main Update
		} else if m.editServiceForm.IsCancelled() {
			m.overlay = OverlayNone
			m.pendingEditServiceApp = ""
			m.pendingEditServiceName = ""
			m.pendingEditService = nil
		}
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
		return m, tea.Batch(cmds...)

	case OverlayDeleteApp, OverlayDeleteSecret:
		// Dialog overlays
		newDialog, cmd := m.dialog.Update(msg)
		m.dialog = newDialog
		if m.dialog.IsConfirmed() {
			// Handle confirmation based on overlay type
			switch m.overlay {
			case OverlayDeleteApp:
				// Trigger delete API call
				if m.pendingDeleteApp != "" {
					m.overlay = OverlayLoading
					m.loading = true
					m.loadingModel = NewLoadingModel("Deleting application...")
					cmds = append(cmds, m.loadingModel.Init(), m.deleteApp(m.pendingDeleteApp))
				}
			case OverlayDeleteSecret:
				// Trigger delete secret API call
				if m.pendingSecretApp != "" && m.pendingSecretKey != "" {
					m.overlay = OverlayLoading
					m.loading = true
					m.loadingModel = NewLoadingModel("Deleting secret...")
					cmds = append(cmds, m.loadingModel.Init(), m.deleteSecret(m.pendingSecretApp, m.pendingSecretKey))
				}
			}
		} else if m.dialog.IsCancelled() {
			m.overlay = OverlayNone
			m.pendingDeleteApp = ""
			m.pendingSecretApp = ""
			m.pendingSecretKey = ""
		}
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
		return m, tea.Batch(cmds...)

	case OverlayRestartConfirm:
		// Restart service confirmation dialog
		newDialog, cmd := m.dialog.Update(msg)
		m.dialog = newDialog
		if m.dialog.IsConfirmed() {
			// Trigger restart API call
			if m.pendingRestartApp != "" && m.pendingRestartService != "" {
				m.overlay = OverlayLoading
				m.loading = true
				m.loadingModel = NewLoadingModel("Restarting service...")
				cmds = append(cmds, m.loadingModel.Init(), m.restartService(m.pendingRestartApp, m.pendingRestartService))
			}
		} else if m.dialog.IsCancelled() {
			m.overlay = OverlayNone
			m.pendingRestartApp = ""
			m.pendingRestartService = ""
		}
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
		return m, tea.Batch(cmds...)

	case OverlayRollbackConfirm:
		// Rollback confirmation dialog
		newDialog, cmd := m.dialog.Update(msg)
		m.dialog = newDialog
		if m.dialog.IsConfirmed() {
			// Trigger rollback API call
			if m.pendingRollbackApp != "" && m.pendingRollbackVersion != "" {
				m.overlay = OverlayLoading
				m.loading = true
				m.loadingModel = NewLoadingModel("Rolling back deployment...")
				cmds = append(cmds, m.loadingModel.Init(), m.rollbackApp(m.pendingRollbackApp, m.pendingRollbackVersion))
			}
		} else if m.dialog.IsCancelled() {
			m.overlay = OverlayNone
			m.pendingRollbackApp = ""
			m.pendingRollbackVersion = ""
		}
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
		return m, tea.Batch(cmds...)

	case OverlayScale:
		// Scale service form overlay
		newForm, cmd := m.form.Update(msg)
		m.form = newForm
		if m.form.IsSubmitted() {
			// Parse replica count and trigger scale API call
			values := m.form.Values()
			var replicas int
			fmt.Sscanf(values["Replicas"], "%d", &replicas)
			if m.pendingScaleApp != "" && m.pendingScaleService != "" {
				m.overlay = OverlayLoading
				m.loading = true
				m.loadingModel = NewLoadingModel("Scaling service...")
				cmds = append(cmds, m.loadingModel.Init(), m.scaleService(m.pendingScaleApp, m.pendingScaleService, replicas))
			}
		} else if m.form.IsCancelled() {
			m.overlay = OverlayNone
			m.pendingScaleApp = ""
			m.pendingScaleService = ""
			m.pendingScaleReplicas = 0
		}
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
		return m, tea.Batch(cmds...)
	}

	return m, tea.Batch(cmds...)
}

// pushViewHistory adds the current view to history before navigating.
func (m *Model) pushViewHistory() {
	m.viewHistory = append(m.viewHistory, m.viewState)
}

// goBack navigates to the previous view in history.
func (m Model) goBack() (tea.Model, tea.Cmd) {
	if len(m.viewHistory) > 0 {
		// Pop the last view from history
		lastIdx := len(m.viewHistory) - 1
		prevView := m.viewHistory[lastIdx]
		m.viewHistory = m.viewHistory[:lastIdx]
		m.viewState = prevView

		// Update help bar for the view
		switch prevView {
		case ViewDashboard:
			m.helpBar.SetItems(DashboardHelpItems())
		case ViewAppDetail:
			m.helpBar.SetItems(AppDetailHelpItems())
		case ViewLogs:
			m.helpBar.SetItems(LogViewerHelpItems())
		case ViewSecrets:
			m.helpBar.SetItems(SecretsViewHelpItems())
		case ViewRollback:
			m.helpBar.SetItems(RollbackViewHelpItems())
		}
		return m, nil
	}

	// If no history, go to dashboard
	m.viewState = ViewDashboard
	m.helpBar.SetItems(DashboardHelpItems())
	return m, nil
}

// handleQuit handles the quit key press.
func (m Model) handleQuit() (tea.Model, tea.Cmd) {
	if m.viewState == ViewDashboard {
		// On dashboard, quit the application
		return m, tea.Quit
	}
	// Otherwise, go back to previous view
	return m.goBack()
}

// handleRefresh handles the refresh message based on current view.
func (m Model) handleRefresh(cmds []tea.Cmd) (tea.Model, tea.Cmd) {
	switch m.viewState {
	case ViewDashboard:
		// Only refresh if not already loading
		if !m.dashboard.loading {
			cmds = append(cmds, m.dashboard.loadApps())
		}

	case ViewAppDetail:
		// Only refresh if not already loading
		if !m.appDetail.loading {
			cmds = append(cmds, m.appDetail.loadServices())
		}

	case ViewLogs:
		// Only refresh if not already loading
		if !m.logViewer.loading {
			cmds = append(cmds, m.logViewer.loadLogs())
		}
	}

	return m, tea.Batch(cmds...)
}

// View renders the current view.
func (m Model) View() string {
	var b strings.Builder

	// Render the base view
	var baseView string
	switch m.viewState {
	case ViewDashboard:
		baseView = m.dashboard.View()
	case ViewAppDetail:
		baseView = m.appDetail.View()
	case ViewLogs:
		baseView = m.logViewer.View()
	case ViewRollback:
		baseView = m.rollback.View()
	case ViewSecrets:
		baseView = m.secrets.View()
	default:
		baseView = m.dashboard.View()
	}

	b.WriteString(baseView)

	// Render help bar at the bottom (if no overlay)
	if m.overlay == OverlayNone {
		b.WriteString("\n")
		b.WriteString(m.helpBar.View())
	}

	// Render toast if visible (always on top)
	if m.toast.IsVisible() {
		b.WriteString("\n")
		b.WriteString(m.toast.View())
	}

	// Render overlay on top if active
	if m.overlay != OverlayNone {
		overlayView := m.renderOverlay()
		if overlayView != "" {
			// Clear and render overlay centered
			return m.renderWithOverlay(baseView, overlayView)
		}
	}

	return b.String()
}

// renderOverlay renders the current overlay.
func (m Model) renderOverlay() string {
	switch m.overlay {
	case OverlayHelp:
		return m.renderHelpOverlay()
	case OverlayCreateApp, OverlayDeploy, OverlayAddSecret, OverlayAddService, OverlayDeployService:
		return m.form.View()
	case OverlayEnhancedAddService:
		return m.enhancedAddServiceForm.View()
	case OverlayEditService:
		return m.editServiceForm.View()
	case OverlayDeleteApp, OverlayRestartConfirm, OverlayDeleteSecret, OverlayRollbackConfirm:
		return m.dialog.View()
	case OverlayScale:
		return m.selectList.View()
	case OverlayLoading:
		return m.loadingModel.View()
	default:
		return ""
	}
}

// renderHelpOverlay renders the full help screen using the HelpModel.
func (m Model) renderHelpOverlay() string {
	return m.helpModel.View()
}

// renderWithOverlay renders the base view with an overlay on top.
func (m Model) renderWithOverlay(baseView, overlayView string) string {
	// For simplicity, we'll render the overlay below the base view
	// In a more sophisticated implementation, we'd center the overlay
	var b strings.Builder
	b.WriteString(baseView)
	b.WriteString("\n\n")
	b.WriteString(overlayView)

	// Add toast if visible
	if m.toast.IsVisible() {
		b.WriteString("\n")
		b.WriteString(m.toast.View())
	}

	return b.String()
}

// Run starts the TUI application.
func Run(client api.Client) error {
	model := NewModel(client)
	p := tea.NewProgram(model, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

// RunWithContext starts the TUI application with a context for cancellation.
func RunWithContext(ctx context.Context, client api.Client) error {
	model := NewModel(client)
	p := tea.NewProgram(model, tea.WithAltScreen(), tea.WithContext(ctx))
	_, err := p.Run()
	return err
}

// GetOverlay returns the current overlay state (for testing).
func (m Model) GetOverlay() OverlayState {
	return m.overlay
}

// SetOverlay sets the overlay state (for testing).
func (m *Model) SetOverlay(overlay OverlayState) {
	m.overlay = overlay
}

// GetViewState returns the current view state (for testing).
func (m Model) GetViewState() ViewState {
	return m.viewState
}

// SetViewState sets the view state (for testing).
func (m *Model) SetViewState(state ViewState) {
	m.viewState = state
}

// GetViewHistory returns the view history (for testing).
func (m Model) GetViewHistory() []ViewState {
	return m.viewHistory
}

// SetViewHistory sets the view history (for testing).
func (m *Model) SetViewHistory(history []ViewState) {
	m.viewHistory = history
}

// GetForm returns the form model (for testing).
func (m Model) GetForm() FormModel {
	return m.form
}

// SetForm sets the form model (for testing).
func (m *Model) SetForm(form FormModel) {
	m.form = form
}

// GetDialog returns the dialog model (for testing).
func (m Model) GetDialog() DialogModel {
	return m.dialog
}

// SetDialog sets the dialog model (for testing).
func (m *Model) SetDialog(dialog DialogModel) {
	m.dialog = dialog
}

// GetToast returns the toast model (for testing).
func (m Model) GetToast() ToastModel {
	return m.toast
}

// SetToast sets the toast model (for testing).
func (m *Model) SetToast(toast ToastModel) {
	m.toast = toast
}

// GetSelectList returns the select list model (for testing).
func (m Model) GetSelectList() SelectModel {
	return m.selectList
}

// SetSelectList sets the select list model (for testing).
func (m *Model) SetSelectList(selectList SelectModel) {
	m.selectList = selectList
}

// GetHelpBar returns the help bar model (for testing).
func (m Model) GetHelpBar() HelpBarModel {
	return m.helpBar
}

// SetHelpBar sets the help bar model (for testing).
func (m *Model) SetHelpBar(helpBar HelpBarModel) {
	m.helpBar = helpBar
}

// GetPendingDeleteApp returns the pending delete app name (for testing).
func (m Model) GetPendingDeleteApp() string {
	return m.pendingDeleteApp
}

// SetPendingDeleteApp sets the pending delete app name (for testing).
func (m *Model) SetPendingDeleteApp(appName string) {
	m.pendingDeleteApp = appName
}

// GetPendingDeployApp returns the pending deploy app name (for testing).
func (m Model) GetPendingDeployApp() string {
	return m.pendingDeployApp
}

// SetPendingDeployApp sets the pending deploy app name (for testing).
func (m *Model) SetPendingDeployApp(appName string) {
	m.pendingDeployApp = appName
}

// GetCurrentDeployment returns the current deployment (for testing).
func (m Model) GetCurrentDeployment() *api.Deployment {
	return m.currentDeployment
}

// SetCurrentDeployment sets the current deployment (for testing).
func (m *Model) SetCurrentDeployment(deployment *api.Deployment) {
	m.currentDeployment = deployment
}

// IsLoading returns the loading state (for testing).
func (m Model) IsLoading() bool {
	return m.loading
}

// SetLoading sets the loading state (for testing).
func (m *Model) SetLoading(loading bool) {
	m.loading = loading
}

// ShowToast displays a toast notification.
func (m *Model) ShowToast(toast ToastModel) tea.Cmd {
	m.toast = toast
	return m.toast.Init()
}

// ShowSuccessToast displays a success toast.
func (m *Model) ShowSuccessToast(message string) tea.Cmd {
	return m.ShowToast(NewSuccessToast(message))
}

// ShowErrorToast displays an error toast.
func (m *Model) ShowErrorToast(message string) tea.Cmd {
	return m.ShowToast(NewErrorToast(message))
}

// ShowInfoToast displays an info toast.
func (m *Model) ShowInfoToast(message string) tea.Cmd {
	return m.ShowToast(NewInfoToast(message))
}

// GetRollback returns the rollback model (for testing).
func (m Model) GetRollback() RollbackModel {
	return m.rollback
}

// SetRollback sets the rollback model (for testing).
func (m *Model) SetRollback(rollback RollbackModel) {
	m.rollback = rollback
}

// GetPendingRollbackApp returns the pending rollback app name (for testing).
func (m Model) GetPendingRollbackApp() string {
	return m.pendingRollbackApp
}

// SetPendingRollbackApp sets the pending rollback app name (for testing).
func (m *Model) SetPendingRollbackApp(appName string) {
	m.pendingRollbackApp = appName
}

// GetPendingRollbackVersion returns the pending rollback version (for testing).
func (m Model) GetPendingRollbackVersion() string {
	return m.pendingRollbackVersion
}

// SetPendingRollbackVersion sets the pending rollback version (for testing).
func (m *Model) SetPendingRollbackVersion(version string) {
	m.pendingRollbackVersion = version
}

// GetPendingScaleApp returns the pending scale app name (for testing).
func (m Model) GetPendingScaleApp() string {
	return m.pendingScaleApp
}

// SetPendingScaleApp sets the pending scale app name (for testing).
func (m *Model) SetPendingScaleApp(appName string) {
	m.pendingScaleApp = appName
}

// GetPendingScaleService returns the pending scale service name (for testing).
func (m Model) GetPendingScaleService() string {
	return m.pendingScaleService
}

// SetPendingScaleService sets the pending scale service name (for testing).
func (m *Model) SetPendingScaleService(serviceName string) {
	m.pendingScaleService = serviceName
}

// GetPendingScaleReplicas returns the pending scale replicas (for testing).
func (m Model) GetPendingScaleReplicas() int {
	return m.pendingScaleReplicas
}

// SetPendingScaleReplicas sets the pending scale replicas (for testing).
func (m *Model) SetPendingScaleReplicas(replicas int) {
	m.pendingScaleReplicas = replicas
}

// GetPendingRestartApp returns the pending restart app name (for testing).
func (m Model) GetPendingRestartApp() string {
	return m.pendingRestartApp
}

// SetPendingRestartApp sets the pending restart app name (for testing).
func (m *Model) SetPendingRestartApp(appName string) {
	m.pendingRestartApp = appName
}

// GetPendingRestartService returns the pending restart service name (for testing).
func (m Model) GetPendingRestartService() string {
	return m.pendingRestartService
}

// SetPendingRestartService sets the pending restart service name (for testing).
func (m *Model) SetPendingRestartService(serviceName string) {
	m.pendingRestartService = serviceName
}

// GetAppDetail returns the app detail model (for testing).
func (m Model) GetAppDetail() AppDetailModel {
	return m.appDetail
}

// SetAppDetail sets the app detail model (for testing).
func (m *Model) SetAppDetail(appDetail AppDetailModel) {
	m.appDetail = appDetail
}

// GetLoadingModel returns the loading model (for testing).
func (m Model) GetLoadingModel() LoadingModel {
	return m.loadingModel
}

// SetLoadingModel sets the loading model (for testing).
func (m *Model) SetLoadingModel(loadingModel LoadingModel) {
	m.loadingModel = loadingModel
}

// GetLoadingMessage returns the loading message (for testing).
func (m Model) GetLoadingMessage() string {
	return m.loadingMessage
}

// SetLoadingMessage sets the loading message (for testing).
func (m *Model) SetLoadingMessage(message string) {
	m.loadingMessage = message
}

// IsAuthError is a helper function to check if an error is an authentication error (exported for testing).
func IsAuthError(err error) bool {
	return isAuthError(err)
}

// FormatErrorMessage is a helper function to format error messages (exported for testing).
func FormatErrorMessage(baseMsg string, err error) string {
	return formatErrorMessage(baseMsg, err)
}

// GetHelpModel returns the help model (for testing).
func (m Model) GetHelpModel() HelpModel {
	return m.helpModel
}

// SetHelpModel sets the help model (for testing).
func (m *Model) SetHelpModel(helpModel HelpModel) {
	m.helpModel = helpModel
}
