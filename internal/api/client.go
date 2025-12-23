// Package api provides the HTTP client for the Narvana API.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ErrorCode represents the type of API error.
type ErrorCode int

const (
	ErrUnknown ErrorCode = iota + 1
	ErrConnection
	ErrAuthentication
	ErrNotFound
	ErrValidation
	ErrRateLimit
	ErrConflict
	ErrInternal
)

// CLIError represents a structured error from the CLI.
type CLIError struct {
	Code    ErrorCode
	Message string
	Details string
	Hint    string
}

func (e *CLIError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s", e.Message, e.Details)
	}
	return e.Message
}

// ExitCode returns the appropriate exit code for this error.
func (e *CLIError) ExitCode() int {
	switch e.Code {
	case ErrConnection:
		return 2
	case ErrAuthentication:
		return 3
	case ErrNotFound:
		return 4
	case ErrValidation:
		return 5
	case ErrRateLimit:
		return 6
	default:
		return 1
	}
}


// AppStatus represents the status of an application.
type AppStatus string

const (
	AppStatusRunning   AppStatus = "running"
	AppStatusDeploying AppStatus = "deploying"
	AppStatusStopped   AppStatus = "stopped"
	AppStatusFailed    AppStatus = "failed"
)

// App represents an application in the Narvana platform.
type App struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Status       AppStatus  `json:"status"`
	ServiceCount int        `json:"service_count"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	LastDeployAt *time.Time `json:"last_deploy_at,omitempty"`
}

// BuildType represents the type of build strategy.
type BuildType string

const (
	BuildTypeOCI     BuildType = "oci"
	BuildTypePureNix BuildType = "pure-nix"
)

// BuildStrategy represents the method used to build an application.
type BuildStrategy string

const (
	BuildStrategyFlake      BuildStrategy = "flake"       // Use existing flake.nix
	BuildStrategyAutoGo     BuildStrategy = "auto-go"     // Generate flake for Go
	BuildStrategyAutoRust   BuildStrategy = "auto-rust"   // Generate flake for Rust
	BuildStrategyAutoNode   BuildStrategy = "auto-node"   // Generate flake for Node.js
	BuildStrategyAutoPython BuildStrategy = "auto-python" // Generate flake for Python
	BuildStrategyDockerfile BuildStrategy = "dockerfile"  // Build from Dockerfile
	BuildStrategyNixpacks   BuildStrategy = "nixpacks"    // Use Nixpacks
	BuildStrategyAuto       BuildStrategy = "auto"        // Auto-detect
)

// ValidBuildStrategies returns all valid build strategy options.
func ValidBuildStrategies() []BuildStrategy {
	return []BuildStrategy{
		BuildStrategyFlake,
		BuildStrategyAutoGo,
		BuildStrategyAutoRust,
		BuildStrategyAutoNode,
		BuildStrategyAutoPython,
		BuildStrategyDockerfile,
		BuildStrategyNixpacks,
		BuildStrategyAuto,
	}
}

// IsValidBuildStrategy checks if a string is a valid build strategy.
func IsValidBuildStrategy(s string) bool {
	for _, valid := range ValidBuildStrategies() {
		if string(valid) == s {
			return true
		}
	}
	return false
}

// BuildStrategyDescriptions returns descriptions for each build strategy.
func BuildStrategyDescriptions() map[BuildStrategy]string {
	return map[BuildStrategy]string{
		BuildStrategyFlake:      "Use existing flake.nix from repository",
		BuildStrategyAutoGo:     "Auto-generate flake for Go applications",
		BuildStrategyAutoRust:   "Auto-generate flake for Rust applications",
		BuildStrategyAutoNode:   "Auto-generate flake for Node.js applications",
		BuildStrategyAutoPython: "Auto-generate flake for Python applications",
		BuildStrategyDockerfile: "Build from Dockerfile (produces OCI image)",
		BuildStrategyNixpacks:   "Use Nixpacks for automatic builds (produces OCI image)",
		BuildStrategyAuto:       "Auto-detect the best build strategy",
	}
}

// NextJSOptions contains Next.js-specific build options.
type NextJSOptions struct {
	OutputMode     string `json:"output_mode,omitempty"`     // "standalone", "export", "default"
	BasePath       string `json:"base_path,omitempty"`       // Base path for deployment
	AssetPrefix    string `json:"asset_prefix,omitempty"`    // CDN prefix for assets
	ImageOptimizer bool   `json:"image_optimizer,omitempty"` // Enable image optimization
}

// DjangoOptions contains Django-specific build options.
type DjangoOptions struct {
	SettingsModule string `json:"settings_module,omitempty"` // e.g., "myapp.settings"
	StaticRoot     string `json:"static_root,omitempty"`     // Static files directory
	CollectStatic  bool   `json:"collect_static,omitempty"`  // Run collectstatic
	Migrations     bool   `json:"migrations,omitempty"`      // Run migrations on deploy
}

// FastAPIOptions contains FastAPI-specific build options.
type FastAPIOptions struct {
	AppModule string `json:"app_module,omitempty"` // e.g., "main:app"
	Workers   int    `json:"workers,omitempty"`    // Uvicorn workers
}

// BuildConfig contains strategy-specific configuration options.
type BuildConfig struct {
	// Common options
	BuildCommand string `json:"build_command,omitempty"`
	StartCommand string `json:"start_command,omitempty"`
	EntryPoint   string `json:"entry_point,omitempty"`
	BuildTimeout int    `json:"build_timeout,omitempty"` // seconds, default 1800

	// Go-specific
	GoVersion  string `json:"go_version,omitempty"`
	CGOEnabled bool   `json:"cgo_enabled,omitempty"`

	// Node.js-specific
	NodeVersion    string `json:"node_version,omitempty"`
	PackageManager string `json:"package_manager,omitempty"` // npm, yarn, pnpm

	// Rust-specific
	RustEdition string `json:"rust_edition,omitempty"`

	// Python-specific
	PythonVersion string `json:"python_version,omitempty"`

	// Framework-specific options
	NextJSOptions  *NextJSOptions  `json:"nextjs_options,omitempty"`
	DjangoOptions  *DjangoOptions  `json:"django_options,omitempty"`
	FastAPIOptions *FastAPIOptions `json:"fastapi_options,omitempty"`

	// Advanced options
	ExtraNixPackages []string          `json:"extra_nix_packages,omitempty"`
	EnvironmentVars  map[string]string `json:"environment_vars,omitempty"`

	// Fallback behavior
	AutoRetryAsOCI bool `json:"auto_retry_as_oci,omitempty"`
}

// DetectionResult contains the results of analyzing a repository.
type DetectionResult struct {
	Strategy             BuildStrategy          `json:"strategy"`
	Framework            string                 `json:"framework"`
	Version              string                 `json:"version"`
	SuggestedConfig      map[string]interface{} `json:"suggested_config,omitempty"`
	RecommendedBuildType BuildType              `json:"recommended_build_type"`
	EntryPoints          []string               `json:"entry_points,omitempty"`
	Confidence           float64                `json:"confidence"`
	Warnings             []string               `json:"warnings,omitempty"`
}

// DeploymentStatus represents the status of a deployment.
type DeploymentStatus string

const (
	DeployStatusPending   DeploymentStatus = "pending"
	DeployStatusBuilding  DeploymentStatus = "building"
	DeployStatusDeploying DeploymentStatus = "deploying"
	DeployStatusSucceeded DeploymentStatus = "succeeded"
	DeployStatusFailed    DeploymentStatus = "failed"
)

// Deployment represents a deployment in the Narvana platform.
type Deployment struct {
	ID           string           `json:"id"`
	AppID        string           `json:"app_id,omitempty"`
	AppName      string           `json:"app_name,omitempty"`
	ServiceName  string           `json:"service_name,omitempty"`
	Version      int              `json:"version,omitempty"`
	GitRef       string           `json:"git_ref,omitempty"`
	GitCommit    string           `json:"git_commit,omitempty"`
	BuildType    BuildType        `json:"build_type"`
	Artifact     string           `json:"artifact,omitempty"`
	Status       DeploymentStatus `json:"status"`
	NodeID       string           `json:"node_id,omitempty"`
	ResourceTier string           `json:"resource_tier,omitempty"`
	URL          string           `json:"url,omitempty"`
	Error        string           `json:"error,omitempty"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at,omitempty"`
	StartedAt    *time.Time       `json:"started_at,omitempty"`
	FinishedAt   *time.Time       `json:"finished_at,omitempty"`
}

// ServiceStatus represents the status of a service.
type ServiceStatus string

const (
	ServiceStatusRunning  ServiceStatus = "running"
	ServiceStatusStarting ServiceStatus = "starting"
	ServiceStatusStopped  ServiceStatus = "stopped"
	ServiceStatusFailed   ServiceStatus = "failed"
)

// SourceType represents the type of source for a service.
type SourceType string

const (
	SourceTypeGit   SourceType = "git"   // Git repo built via Nix flake
	SourceTypeFlake SourceType = "flake" // Direct flake URI (e.g., nixpkgs#redis)
	SourceTypeImage SourceType = "image" // Pre-built OCI image
)

// PortMapping defines a port mapping for a service.
type PortMapping struct {
	ContainerPort int    `json:"container_port"`
	Protocol      string `json:"protocol,omitempty"` // tcp or udp, defaults to tcp
}

// HealthCheckConfig defines health check settings for a service.
type HealthCheckConfig struct {
	Path            string `json:"path,omitempty"`
	Port            int    `json:"port,omitempty"`
	IntervalSeconds int    `json:"interval_seconds,omitempty"`
	TimeoutSeconds  int    `json:"timeout_seconds,omitempty"`
	Retries         int    `json:"retries,omitempty"`
}

// Service represents a service within an application.
type Service struct {
	Name          string        `json:"name"`
	AppName       string        `json:"app_name,omitempty"`
	Status        ServiceStatus `json:"status,omitempty"`
	Replicas      int           `json:"replicas"`
	ReadyReplicas int           `json:"ready_replicas,omitempty"`
	ResourceTier  string        `json:"resource_tier"`

	// Source configuration (exactly one must be set)
	SourceType SourceType `json:"source_type,omitempty"`

	// Git source (SourceTypeGit)
	GitRepo     string `json:"git_repo,omitempty"`     // e.g., "github.com/company/web-ui"
	GitRef      string `json:"git_ref,omitempty"`      // Branch/tag/commit (default: "main")
	FlakeOutput string `json:"flake_output,omitempty"` // Output path (default: "packages.x86_64-linux.default")

	// Flake source (SourceTypeFlake)
	FlakeURI string `json:"flake_uri,omitempty"` // e.g., "github:owner/repo#packages.x86_64-linux.api"

	// Image source (SourceTypeImage)
	Image string `json:"image,omitempty"` // e.g., "docker.io/postgres:16"

	// Build strategy
	BuildStrategy BuildStrategy `json:"build_strategy,omitempty"`
	BuildConfig   *BuildConfig  `json:"build_config,omitempty"`

	// Runtime configuration
	Ports       []PortMapping      `json:"ports,omitempty"`
	HealthCheck *HealthCheckConfig `json:"health_check,omitempty"`
	DependsOn   []string           `json:"depends_on,omitempty"`
	EnvVars     map[string]string  `json:"env_vars,omitempty"`
}

// CreateServiceRequest represents a request to create a new service.
type CreateServiceRequest struct {
	Name string `json:"name"`

	// Source (exactly one required)
	GitRepo     string `json:"git_repo,omitempty"`
	GitRef      string `json:"git_ref,omitempty"`      // Default: "main"
	FlakeOutput string `json:"flake_output,omitempty"` // Default: "packages.x86_64-linux.default"
	FlakeURI    string `json:"flake_uri,omitempty"`
	Image       string `json:"image,omitempty"`

	// Build strategy
	BuildStrategy BuildStrategy `json:"build_strategy,omitempty"` // Default: "flake"
	BuildConfig   *BuildConfig  `json:"build_config,omitempty"`

	// Runtime
	ResourceTier string             `json:"resource_tier,omitempty"` // Default: "small"
	Replicas     int                `json:"replicas,omitempty"`      // Default: 1
	Ports        []PortMapping      `json:"ports,omitempty"`
	HealthCheck  *HealthCheckConfig `json:"health_check,omitempty"`
	DependsOn    []string           `json:"depends_on,omitempty"`
	EnvVars      map[string]string  `json:"env_vars,omitempty"`
}

// UpdateServiceRequest represents a request to update a service.
type UpdateServiceRequest struct {
	// Source updates (can change source type)
	GitRepo     *string `json:"git_repo,omitempty"`
	GitRef      *string `json:"git_ref,omitempty"`
	FlakeOutput *string `json:"flake_output,omitempty"`
	FlakeURI    *string `json:"flake_uri,omitempty"`
	Image       *string `json:"image,omitempty"`

	// Build strategy updates
	BuildStrategy *BuildStrategy `json:"build_strategy,omitempty"`
	BuildConfig   *BuildConfig   `json:"build_config,omitempty"`

	// Runtime updates
	ResourceTier *string            `json:"resource_tier,omitempty"`
	Replicas     *int               `json:"replicas,omitempty"`
	Ports        []PortMapping      `json:"ports,omitempty"`
	HealthCheck  *HealthCheckConfig `json:"health_check,omitempty"`
	DependsOn    []string           `json:"depends_on,omitempty"`
	EnvVars      map[string]string  `json:"env_vars,omitempty"`
}

// DeployServiceRequest represents a request to deploy a specific service.
type DeployServiceRequest struct {
	GitRef string `json:"git_ref,omitempty"` // Optional git ref override
}

// LogLevel represents the severity level of a log entry.
type LogLevel string

const (
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
	LogLevelDebug LogLevel = "debug"
)

// LogEntry represents a single log entry.
type LogEntry struct {
	ID           string    `json:"id,omitempty"`
	DeploymentID string    `json:"deployment_id,omitempty"`
	Timestamp    time.Time `json:"timestamp"`
	Source       string    `json:"source,omitempty"` // "build" or "runtime"
	Service      string    `json:"service,omitempty"`
	Level        string    `json:"level"`
	Message      string    `json:"message"`
}

// Secret represents an encrypted environment variable for an application.
type Secret struct {
	Key       string    `json:"key"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateSecretRequest represents a request to create a new secret.
type CreateSecretRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}


// CreateAppRequest represents a request to create a new application.
type CreateAppRequest struct {
	Name string `json:"name"`
}

// DeployOptions represents options for deploying an application.
type DeployOptions struct {
	BuildType BuildType `json:"build_type,omitempty"`
}

// LogOptions represents options for fetching logs.
type LogOptions struct {
	Service string `json:"service,omitempty"`
	Tail    int    `json:"tail,omitempty"`
	Follow  bool   `json:"-"` // Not sent to API, used for streaming
}

// Client defines the interface for interacting with the Narvana API.
type Client interface {
	// Authentication
	ValidateToken(ctx context.Context) error

	// Applications
	ListApps(ctx context.Context) ([]App, error)
	GetApp(ctx context.Context, name string) (*App, error)
	CreateApp(ctx context.Context, req CreateAppRequest) (*App, error)
	DeleteApp(ctx context.Context, name string) error

	// Deployments
	Deploy(ctx context.Context, appName string, opts DeployOptions) (*Deployment, error)
	GetDeployment(ctx context.Context, appName, deployID string) (*Deployment, error)
	ListDeployments(ctx context.Context, appName string) ([]Deployment, error)
	Rollback(ctx context.Context, appName string, version string) (*Deployment, error)
	StreamDeploymentStatus(ctx context.Context, appName, deployID string) (<-chan DeploymentStatusEvent, error)

	// Services
	ListServices(ctx context.Context, appName string) ([]Service, error)
	GetService(ctx context.Context, appName, serviceName string) (*Service, error)
	CreateService(ctx context.Context, appName string, req CreateServiceRequest) (*Service, error)
	UpdateService(ctx context.Context, appName, serviceName string, req UpdateServiceRequest) (*Service, error)
	DeleteService(ctx context.Context, appName, serviceName string) error
	DeployService(ctx context.Context, appName, serviceName string, req DeployServiceRequest) (*Deployment, error)
	ScaleService(ctx context.Context, appName, serviceName string, replicas int) error
	RestartService(ctx context.Context, appName, serviceName string) error

	// Build Detection
	DetectBuildStrategy(ctx context.Context, gitRepo string) (*DetectionResult, error)

	// Logs
	GetLogs(ctx context.Context, appName string, opts LogOptions) ([]LogEntry, error)
	StreamLogs(ctx context.Context, appName string, opts LogOptions) (<-chan LogEntry, error)

	// Secrets
	ListSecrets(ctx context.Context, appName string) ([]Secret, error)
	CreateSecret(ctx context.Context, appName string, req CreateSecretRequest) (*Secret, error)
	DeleteSecret(ctx context.Context, appName, key string) error
}

// DeploymentStatusEvent represents a status update during deployment streaming.
type DeploymentStatusEvent struct {
	Status    DeploymentStatus `json:"status"`
	Message   string           `json:"message,omitempty"`
	URL       string           `json:"url,omitempty"`
	Error     string           `json:"error,omitempty"`
	Timestamp time.Time        `json:"timestamp"`
}


// HTTPClient implements the Client interface using HTTP.
type HTTPClient struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

// NewHTTPClient creates a new HTTP client for the Narvana API.
func NewHTTPClient(baseURL, token string) *HTTPClient {
	return &HTTPClient{
		baseURL: baseURL,
		token:   token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// NewHTTPClientWithHTTPClient creates a new HTTP client with a custom http.Client.
func NewHTTPClientWithHTTPClient(baseURL, token string, httpClient *http.Client) *HTTPClient {
	return &HTTPClient{
		baseURL:    baseURL,
		token:      token,
		httpClient: httpClient,
	}
}

// doRequest performs an HTTP request with authentication.
func (c *HTTPClient) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, &CLIError{
				Code:    ErrUnknown,
				Message: "failed to marshal request body",
				Details: err.Error(),
			}
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, &CLIError{
			Code:    ErrUnknown,
			Message: "failed to create request",
			Details: err.Error(),
		}
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &CLIError{
			Code:    ErrConnection,
			Message: fmt.Sprintf("unable to connect to %s", c.baseURL),
			Details: err.Error(),
			Hint:    "Check your network connection and API URL",
		}
	}

	return resp, nil
}


// handleResponse processes an HTTP response and handles errors.
func (c *HTTPClient) handleResponse(resp *http.Response, result interface{}) error {
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &CLIError{
			Code:    ErrUnknown,
			Message: "failed to read response body",
			Details: err.Error(),
		}
	}

	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated, http.StatusAccepted:
		if result != nil && len(body) > 0 {
			if err := json.Unmarshal(body, result); err != nil {
				return &CLIError{
					Code:    ErrUnknown,
					Message: "failed to parse response",
					Details: err.Error(),
				}
			}
		}
		return nil

	case http.StatusNoContent:
		return nil

	case http.StatusUnauthorized, http.StatusForbidden:
		return &CLIError{
			Code:    ErrAuthentication,
			Message: "authentication failed",
			Details: string(body),
			Hint:    "Run `narvana login` to authenticate",
		}

	case http.StatusNotFound:
		var apiErr struct {
			ResourceType string `json:"resource_type"`
			Identifier   string `json:"identifier"`
			Message      string `json:"message"`
		}
		if err := json.Unmarshal(body, &apiErr); err == nil && apiErr.ResourceType != "" {
			return &CLIError{
				Code:    ErrNotFound,
				Message: fmt.Sprintf("%s '%s' not found", apiErr.ResourceType, apiErr.Identifier),
				Hint:    "Check the name and try again",
			}
		}
		return &CLIError{
			Code:    ErrNotFound,
			Message: "resource not found",
			Details: string(body),
			Hint:    "Check the name and try again",
		}

	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return &CLIError{
			Code:    ErrValidation,
			Message: "validation error",
			Details: string(body),
		}

	case http.StatusTooManyRequests:
		return &CLIError{
			Code:    ErrRateLimit,
			Message: "rate limited",
			Details: string(body),
			Hint:    "Wait and try again",
		}

	case http.StatusConflict:
		return &CLIError{
			Code:    ErrConflict,
			Message: "conflict",
			Details: string(body),
		}

	default:
		return &CLIError{
			Code:    ErrInternal,
			Message: fmt.Sprintf("unexpected status code: %d", resp.StatusCode),
			Details: string(body),
			Hint:    "If this persists, please report the issue",
		}
	}
}


// ValidateToken validates the current authentication token.
func (c *HTTPClient) ValidateToken(ctx context.Context) error {
	resp, err := c.doRequest(ctx, http.MethodGet, "/v1/auth/validate", nil)
	if err != nil {
		return err
	}
	return c.handleResponse(resp, nil)
}

// ListApps returns all applications for the authenticated user.
func (c *HTTPClient) ListApps(ctx context.Context) ([]App, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, "/v1/apps", nil)
	if err != nil {
		return nil, err
	}

	var apps []App
	if err := c.handleResponse(resp, &apps); err != nil {
		return nil, err
	}
	return apps, nil
}

// GetApp returns a specific application by name.
func (c *HTTPClient) GetApp(ctx context.Context, name string) (*App, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, "/v1/apps/"+name, nil)
	if err != nil {
		return nil, err
	}

	var app App
	if err := c.handleResponse(resp, &app); err != nil {
		return nil, err
	}
	return &app, nil
}

// CreateApp creates a new application.
func (c *HTTPClient) CreateApp(ctx context.Context, req CreateAppRequest) (*App, error) {
	resp, err := c.doRequest(ctx, http.MethodPost, "/v1/apps", req)
	if err != nil {
		return nil, err
	}

	var app App
	if err := c.handleResponse(resp, &app); err != nil {
		return nil, err
	}
	return &app, nil
}

// DeleteApp deletes an application by name.
func (c *HTTPClient) DeleteApp(ctx context.Context, name string) error {
	resp, err := c.doRequest(ctx, http.MethodDelete, "/v1/apps/"+name, nil)
	if err != nil {
		return err
	}
	return c.handleResponse(resp, nil)
}


// Deploy triggers a deployment for an application.
func (c *HTTPClient) Deploy(ctx context.Context, appName string, opts DeployOptions) (*Deployment, error) {
	resp, err := c.doRequest(ctx, http.MethodPost, "/v1/apps/"+appName+"/deployments", opts)
	if err != nil {
		return nil, err
	}

	var deployment Deployment
	if err := c.handleResponse(resp, &deployment); err != nil {
		return nil, err
	}
	return &deployment, nil
}

// GetDeployment returns a specific deployment.
func (c *HTTPClient) GetDeployment(ctx context.Context, appName, deployID string) (*Deployment, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, "/v1/apps/"+appName+"/deployments/"+deployID, nil)
	if err != nil {
		return nil, err
	}

	var deployment Deployment
	if err := c.handleResponse(resp, &deployment); err != nil {
		return nil, err
	}
	return &deployment, nil
}

// ListDeployments returns all deployments for an application.
func (c *HTTPClient) ListDeployments(ctx context.Context, appName string) ([]Deployment, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, "/v1/apps/"+appName+"/deployments", nil)
	if err != nil {
		return nil, err
	}

	var deployments []Deployment
	if err := c.handleResponse(resp, &deployments); err != nil {
		return nil, err
	}
	return deployments, nil
}

// Rollback reverts to a previous deployment version.
func (c *HTTPClient) Rollback(ctx context.Context, appName string, version string) (*Deployment, error) {
	body := map[string]string{}
	if version != "" {
		body["version"] = version
	}

	resp, err := c.doRequest(ctx, http.MethodPost, "/v1/apps/"+appName+"/rollback", body)
	if err != nil {
		return nil, err
	}

	var deployment Deployment
	if err := c.handleResponse(resp, &deployment); err != nil {
		return nil, err
	}
	return &deployment, nil
}


// ListServices returns all services for an application.
func (c *HTTPClient) ListServices(ctx context.Context, appName string) ([]Service, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, "/v1/apps/"+appName+"/services", nil)
	if err != nil {
		return nil, err
	}

	var services []Service
	if err := c.handleResponse(resp, &services); err != nil {
		return nil, err
	}
	return services, nil
}

// GetService returns a specific service by name.
func (c *HTTPClient) GetService(ctx context.Context, appName, serviceName string) (*Service, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, "/v1/apps/"+appName+"/services/"+serviceName, nil)
	if err != nil {
		return nil, err
	}

	var service Service
	if err := c.handleResponse(resp, &service); err != nil {
		return nil, err
	}
	return &service, nil
}

// CreateService creates a new service for an application.
func (c *HTTPClient) CreateService(ctx context.Context, appName string, req CreateServiceRequest) (*Service, error) {
	resp, err := c.doRequest(ctx, http.MethodPost, "/v1/apps/"+appName+"/services", req)
	if err != nil {
		return nil, err
	}

	var service Service
	if err := c.handleResponse(resp, &service); err != nil {
		return nil, err
	}
	return &service, nil
}

// UpdateService updates an existing service.
func (c *HTTPClient) UpdateService(ctx context.Context, appName, serviceName string, req UpdateServiceRequest) (*Service, error) {
	resp, err := c.doRequest(ctx, http.MethodPatch, "/v1/apps/"+appName+"/services/"+serviceName, req)
	if err != nil {
		return nil, err
	}

	var service Service
	if err := c.handleResponse(resp, &service); err != nil {
		return nil, err
	}
	return &service, nil
}

// DeleteService deletes a service from an application.
func (c *HTTPClient) DeleteService(ctx context.Context, appName, serviceName string) error {
	resp, err := c.doRequest(ctx, http.MethodDelete, "/v1/apps/"+appName+"/services/"+serviceName, nil)
	if err != nil {
		return err
	}
	return c.handleResponse(resp, nil)
}

// DeployService triggers a deployment for a specific service.
func (c *HTTPClient) DeployService(ctx context.Context, appName, serviceName string, req DeployServiceRequest) (*Deployment, error) {
	resp, err := c.doRequest(ctx, http.MethodPost, "/v1/apps/"+appName+"/services/"+serviceName+"/deploy", req)
	if err != nil {
		return nil, err
	}

	var deployment Deployment
	if err := c.handleResponse(resp, &deployment); err != nil {
		return nil, err
	}
	return &deployment, nil
}

// ScaleService adjusts the replica count for a service.
func (c *HTTPClient) ScaleService(ctx context.Context, appName, serviceName string, replicas int) error {
	body := map[string]int{"replicas": replicas}
	resp, err := c.doRequest(ctx, http.MethodPatch, "/v1/apps/"+appName+"/services/"+serviceName+"/scale", body)
	if err != nil {
		return err
	}
	return c.handleResponse(resp, nil)
}

// RestartService restarts a specific service.
func (c *HTTPClient) RestartService(ctx context.Context, appName, serviceName string) error {
	resp, err := c.doRequest(ctx, http.MethodPost, "/v1/apps/"+appName+"/services/"+serviceName+"/restart", nil)
	if err != nil {
		return err
	}
	return c.handleResponse(resp, nil)
}

// DetectBuildStrategyRequest represents a request to detect build strategy.
type DetectBuildStrategyRequest struct {
	GitRepo string `json:"git_repo"`
}

// DetectBuildStrategy detects the build strategy for a git repository.
func (c *HTTPClient) DetectBuildStrategy(ctx context.Context, gitRepo string) (*DetectionResult, error) {
	req := DetectBuildStrategyRequest{GitRepo: gitRepo}
	resp, err := c.doRequest(ctx, http.MethodPost, "/v1/detect", req)
	if err != nil {
		return nil, err
	}

	var result DetectionResult
	if err := c.handleResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// LogsResponse represents the response from the logs API.
type LogsResponse struct {
	DeploymentID string     `json:"deployment_id"`
	Logs         []LogEntry `json:"logs"`
}

// GetLogs returns logs for an application.
func (c *HTTPClient) GetLogs(ctx context.Context, appName string, opts LogOptions) ([]LogEntry, error) {
	path := "/v1/apps/" + appName + "/logs"
	query := ""
	if opts.Service != "" {
		query += "service=" + opts.Service
	}
	if opts.Tail > 0 {
		if query != "" {
			query += "&"
		}
		query += fmt.Sprintf("limit=%d", opts.Tail)
	}
	if query != "" {
		path += "?" + query
	}

	resp, err := c.doRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var logsResp LogsResponse
	if err := c.handleResponse(resp, &logsResp); err != nil {
		return nil, err
	}
	return logsResp.Logs, nil
}


// StreamDeploymentStatus streams deployment status updates using Server-Sent Events.
func (c *HTTPClient) StreamDeploymentStatus(ctx context.Context, appName, deployID string) (<-chan DeploymentStatusEvent, error) {
	url := c.baseURL + "/v1/apps/" + appName + "/deployments/" + deployID + "/stream"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, &CLIError{
			Code:    ErrUnknown,
			Message: "failed to create request",
			Details: err.Error(),
		}
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &CLIError{
			Code:    ErrConnection,
			Message: fmt.Sprintf("unable to connect to %s", c.baseURL),
			Details: err.Error(),
			Hint:    "Check your network connection and API URL",
		}
	}

	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return nil, c.mapStatusCodeToError(resp.StatusCode, body)
	}

	ch := make(chan DeploymentStatusEvent)
	go c.readSSEStream(ctx, resp.Body, ch)
	return ch, nil
}

// readSSEStream reads Server-Sent Events from a response body.
func (c *HTTPClient) readSSEStream(ctx context.Context, body io.ReadCloser, ch chan<- DeploymentStatusEvent) {
	defer close(ch)
	defer body.Close()

	decoder := json.NewDecoder(body)
	for {
		select {
		case <-ctx.Done():
			return
		default:
			var event DeploymentStatusEvent
			if err := decoder.Decode(&event); err != nil {
				if err == io.EOF {
					return
				}
				// Skip malformed events
				continue
			}
			select {
			case ch <- event:
			case <-ctx.Done():
				return
			}
		}
	}
}


// StreamLogs streams log entries in real-time using Server-Sent Events.
func (c *HTTPClient) StreamLogs(ctx context.Context, appName string, opts LogOptions) (<-chan LogEntry, error) {
	path := "/v1/apps/" + appName + "/logs/stream"
	query := ""
	if opts.Service != "" {
		query += "service=" + opts.Service
	}
	if opts.Tail > 0 {
		if query != "" {
			query += "&"
		}
		query += fmt.Sprintf("tail=%d", opts.Tail)
	}
	if query != "" {
		path += "?" + query
	}

	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, &CLIError{
			Code:    ErrUnknown,
			Message: "failed to create request",
			Details: err.Error(),
		}
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &CLIError{
			Code:    ErrConnection,
			Message: fmt.Sprintf("unable to connect to %s", c.baseURL),
			Details: err.Error(),
			Hint:    "Check your network connection and API URL",
		}
	}

	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return nil, c.mapStatusCodeToError(resp.StatusCode, body)
	}

	ch := make(chan LogEntry)
	go c.readLogStream(ctx, resp.Body, ch)
	return ch, nil
}

// readLogStream reads log entries from a streaming response body.
func (c *HTTPClient) readLogStream(ctx context.Context, body io.ReadCloser, ch chan<- LogEntry) {
	defer close(ch)
	defer body.Close()

	decoder := json.NewDecoder(body)
	for {
		select {
		case <-ctx.Done():
			return
		default:
			var entry LogEntry
			if err := decoder.Decode(&entry); err != nil {
				if err == io.EOF {
					return
				}
				// Skip malformed entries
				continue
			}
			select {
			case ch <- entry:
			case <-ctx.Done():
				return
			}
		}
	}
}

// mapStatusCodeToError maps HTTP status codes to CLIError.
func (c *HTTPClient) mapStatusCodeToError(statusCode int, body []byte) error {
	switch statusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return &CLIError{
			Code:    ErrAuthentication,
			Message: "authentication failed",
			Details: string(body),
			Hint:    "Run `narvana login` to authenticate",
		}
	case http.StatusNotFound:
		return &CLIError{
			Code:    ErrNotFound,
			Message: "resource not found",
			Details: string(body),
			Hint:    "Check the name and try again",
		}
	case http.StatusTooManyRequests:
		return &CLIError{
			Code:    ErrRateLimit,
			Message: "rate limited",
			Details: string(body),
			Hint:    "Wait and try again",
		}
	default:
		return &CLIError{
			Code:    ErrInternal,
			Message: fmt.Sprintf("unexpected status code: %d", statusCode),
			Details: string(body),
			Hint:    "If this persists, please report the issue",
		}
	}
}

// ListSecrets returns all secrets for an application (keys only, values hidden).
func (c *HTTPClient) ListSecrets(ctx context.Context, appName string) ([]Secret, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, "/v1/apps/"+appName+"/secrets", nil)
	if err != nil {
		return nil, err
	}

	var secrets []Secret
	if err := c.handleResponse(resp, &secrets); err != nil {
		return nil, err
	}
	return secrets, nil
}

// CreateSecret creates a new secret for an application.
func (c *HTTPClient) CreateSecret(ctx context.Context, appName string, req CreateSecretRequest) (*Secret, error) {
	resp, err := c.doRequest(ctx, http.MethodPost, "/v1/apps/"+appName+"/secrets", req)
	if err != nil {
		return nil, err
	}

	var secret Secret
	if err := c.handleResponse(resp, &secret); err != nil {
		return nil, err
	}
	return &secret, nil
}

// DeleteSecret deletes a secret from an application.
func (c *HTTPClient) DeleteSecret(ctx context.Context, appName, key string) error {
	resp, err := c.doRequest(ctx, http.MethodDelete, "/v1/apps/"+appName+"/secrets/"+key, nil)
	if err != nil {
		return err
	}
	return c.handleResponse(resp, nil)
}

// Ensure HTTPClient implements Client interface.
var _ Client = (*HTTPClient)(nil)
