// Package cmd contains the CLI command definitions.
package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/narvanalabs/narvana-cli/internal/api"
	"github.com/narvanalabs/narvana-cli/internal/errors"
)

var servicesCmd = &cobra.Command{
	Use:   "services",
	Short: "Manage application services",
	Long:  `List, add, deploy, scale, and manage services within an application.`,
}

var servicesListCmd = &cobra.Command{
	Use:   "list <app>",
	Short: "List services for an application",
	Long:  `Display all services for the specified application with their source configuration, status, replica count, and resource tier.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runServicesList,
}

var servicesAddCmd = &cobra.Command{
	Use:   "add <app>",
	Short: "Add a new service to an application",
	Long: `Add a new service to an application with the specified source configuration.

Source types (exactly one required):
  --git-repo    Git repository URL (e.g., github.com/owner/repo)
  --flake       Nix flake URI (e.g., github:NixOS/nixpkgs#redis)
  --image       OCI container image (e.g., docker.io/postgres:16)

Build strategies (for git repos):
  flake         Use existing flake.nix from repository (default)
  auto          Auto-detect the best build strategy
  auto-go       Auto-generate flake for Go applications
  auto-rust     Auto-generate flake for Rust applications
  auto-node     Auto-generate flake for Node.js applications
  auto-python   Auto-generate flake for Python applications
  dockerfile    Build from Dockerfile (produces OCI image)
  nixpacks      Use Nixpacks for automatic builds (produces OCI image)

Examples:
  # Add a service from a git repository (uses flake.nix by default)
  narvana services add myapp --name api --git-repo github.com/company/backend

  # Add a service with auto-detection of build strategy
  narvana services add myapp --name api --git-repo github.com/company/backend --build-strategy auto

  # Add a Go service with auto-generated flake
  narvana services add myapp --name api --git-repo github.com/company/go-api --build-strategy auto-go

  # Add a service using Dockerfile
  narvana services add myapp --name api --git-repo github.com/company/backend --build-strategy dockerfile

  # Add a service with specific git ref and flake output
  narvana services add myapp --name api --git-repo github.com/company/backend --ref release/v2.0 --output packages.x86_64-linux.api

  # Add a service from a flake reference
  narvana services add myapp --name redis --flake github:NixOS/nixpkgs/nixos-24.05#redis

  # Add a service from a container image
  narvana services add myapp --name postgres --image docker.io/postgres:16

  # Add a service with dependencies
  narvana services add myapp --name web --git-repo github.com/company/frontend --depends-on api,redis`,
	Args: cobra.ExactArgs(1),
	RunE: runServicesAdd,
}

var servicesDeployCmd = &cobra.Command{
	Use:   "deploy <app> <service>",
	Short: "Deploy a specific service",
	Long: `Trigger a deployment for a specific service within an application.

Examples:
  # Deploy a service using its configured source
  narvana services deploy myapp api

  # Deploy a service at a specific git ref
  narvana services deploy myapp api --ref feature/new-endpoint`,
	Args: cobra.ExactArgs(2),
	RunE: runServicesDeploy,
}

var servicesRemoveCmd = &cobra.Command{
	Use:   "remove <app> <service>",
	Short: "Remove a service from an application",
	Long:  `Remove a service from an application. This will stop any running deployments for the service.`,
	Args:  cobra.ExactArgs(2),
	RunE:  runServicesRemove,
}

var servicesScaleCmd = &cobra.Command{
	Use:   "scale <app> <service>",
	Short: "Scale a service",
	Long:  `Adjust the replica count for a specific service.`,
	Args:  cobra.ExactArgs(2),
	RunE:  runServicesScale,
}

var servicesRestartCmd = &cobra.Command{
	Use:   "restart <app> <service>",
	Short: "Restart a service",
	Long:  `Restart a specific service within an application.`,
	Args:  cobra.ExactArgs(2),
	RunE:  runServicesRestart,
}

// Flags for add command
var (
	serviceName          string
	serviceGitRepo       string
	serviceGitRef        string
	serviceFlakeOut      string
	serviceFlakeURI      string
	serviceImage         string
	serviceDependsOn     string
	serviceTier          string
	serviceReplicas      int
	serviceBuildStrategy string
	serviceAutoDetect    bool

	// Build config flags
	serviceBuildCommand  string
	serviceStartCommand  string
	serviceEntryPoint    string
	serviceBuildTimeout  int
	serviceGoVersion     string
	serviceNodeVersion   string
	servicePythonVersion string
	serviceRustEdition   string
	servicePackageManager string
)

// Flags for deploy command
var deployGitRef string

// Flags for scale command
var replicas int

func init() {
	rootCmd.AddCommand(servicesCmd)
	servicesCmd.AddCommand(servicesListCmd)
	servicesCmd.AddCommand(servicesAddCmd)
	servicesCmd.AddCommand(servicesDeployCmd)
	servicesCmd.AddCommand(servicesRemoveCmd)
	servicesCmd.AddCommand(servicesScaleCmd)
	servicesCmd.AddCommand(servicesRestartCmd)

	// Add command flags
	servicesAddCmd.Flags().StringVar(&serviceName, "name", "", "Service name (required)")
	servicesAddCmd.Flags().StringVar(&serviceGitRepo, "git-repo", "", "Git repository URL")
	servicesAddCmd.Flags().StringVar(&serviceGitRef, "ref", "", "Git ref (branch, tag, or commit) - default: main")
	servicesAddCmd.Flags().StringVar(&serviceFlakeOut, "output", "", "Flake output path - default: packages.x86_64-linux.default")
	servicesAddCmd.Flags().StringVar(&serviceFlakeURI, "flake", "", "Nix flake URI (e.g., github:NixOS/nixpkgs#redis)")
	servicesAddCmd.Flags().StringVar(&serviceImage, "image", "", "OCI container image reference")
	servicesAddCmd.Flags().StringVar(&serviceDependsOn, "depends-on", "", "Comma-separated list of service dependencies")
	servicesAddCmd.Flags().StringVar(&serviceTier, "tier", "small", "Resource tier (nano, small, medium, large, xlarge)")
	servicesAddCmd.Flags().IntVar(&serviceReplicas, "replicas", 1, "Number of replicas")
	servicesAddCmd.Flags().StringVar(&serviceBuildStrategy, "build-strategy", "", "Build strategy (flake, auto, auto-go, auto-rust, auto-node, auto-python, dockerfile, nixpacks)")
	servicesAddCmd.Flags().BoolVar(&serviceAutoDetect, "auto-detect", false, "Auto-detect build strategy from repository")

	// Build config flags
	servicesAddCmd.Flags().StringVar(&serviceBuildCommand, "build-command", "", "Custom build command")
	servicesAddCmd.Flags().StringVar(&serviceStartCommand, "start-command", "", "Custom start command")
	servicesAddCmd.Flags().StringVar(&serviceEntryPoint, "entry-point", "", "Entry point for multi-binary projects (e.g., cmd/api)")
	servicesAddCmd.Flags().IntVar(&serviceBuildTimeout, "build-timeout", 0, "Build timeout in seconds (default: 1800)")
	servicesAddCmd.Flags().StringVar(&serviceGoVersion, "go-version", "", "Go version for auto-go strategy (e.g., 1.21)")
	servicesAddCmd.Flags().StringVar(&serviceNodeVersion, "node-version", "", "Node.js version for auto-node strategy (e.g., 20)")
	servicesAddCmd.Flags().StringVar(&servicePythonVersion, "python-version", "", "Python version for auto-python strategy (e.g., 3.11)")
	servicesAddCmd.Flags().StringVar(&serviceRustEdition, "rust-edition", "", "Rust edition for auto-rust strategy (e.g., 2021)")
	servicesAddCmd.Flags().StringVar(&servicePackageManager, "package-manager", "", "Package manager for auto-node strategy (npm, yarn, pnpm)")

	servicesAddCmd.MarkFlagRequired("name")

	// Deploy command flags
	servicesDeployCmd.Flags().StringVar(&deployGitRef, "ref", "", "Git ref override for deployment")

	// Scale flags
	servicesScaleCmd.Flags().IntVar(&replicas, "replicas", 0, "Number of replicas (required)")
	servicesScaleCmd.MarkFlagRequired("replicas")
}

func runServicesList(cmd *cobra.Command, args []string) error {
	appName := args[0]

	client, err := GetAPIClient()
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	services, err := client.ListServices(cmd.Context(), appName)
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	if jsonOutput {
		PrintOutput(GetFormatter().FormatServicesJSON(services))
	} else {
		PrintOutput(GetFormatter().FormatServicesTable(services))
	}
	return nil
}

func runServicesAdd(cmd *cobra.Command, args []string) error {
	appName := args[0]

	// Validate that exactly one source type is specified
	sourceCount := 0
	if serviceGitRepo != "" {
		sourceCount++
	}
	if serviceFlakeURI != "" {
		sourceCount++
	}
	if serviceImage != "" {
		sourceCount++
	}

	if sourceCount == 0 {
		cliErr := errors.NewValidationError("source", "exactly one of --git-repo, --flake, or --image is required")
		PrintError(cliErr)
		os.Exit(cliErr.ExitCode())
		return nil
	}
	if sourceCount > 1 {
		cliErr := errors.NewValidationError("source", "only one of --git-repo, --flake, or --image can be specified")
		PrintError(cliErr)
		os.Exit(cliErr.ExitCode())
		return nil
	}

	// Auto-detect is only valid for git repos
	if serviceAutoDetect && serviceGitRepo == "" {
		cliErr := errors.NewValidationError("auto-detect", "can only be used with --git-repo")
		PrintError(cliErr)
		os.Exit(cliErr.ExitCode())
		return nil
	}

	// Cannot use both --auto-detect and --build-strategy
	if serviceAutoDetect && serviceBuildStrategy != "" {
		cliErr := errors.NewValidationError("flags", "cannot use both --auto-detect and --build-strategy")
		PrintError(cliErr)
		os.Exit(cliErr.ExitCode())
		return nil
	}

	// Validate build strategy if specified
	if serviceBuildStrategy != "" {
		if !api.IsValidBuildStrategy(serviceBuildStrategy) {
			validStrategies := []string{}
			for _, s := range api.ValidBuildStrategies() {
				validStrategies = append(validStrategies, string(s))
			}
			cliErr := errors.NewValidationError("build-strategy", fmt.Sprintf("must be one of: %s", strings.Join(validStrategies, ", ")))
			PrintError(cliErr)
			os.Exit(cliErr.ExitCode())
			return nil
		}

		// Build strategy is only valid for git repos
		if serviceGitRepo == "" {
			cliErr := errors.NewValidationError("build-strategy", "can only be used with --git-repo")
			PrintError(cliErr)
			os.Exit(cliErr.ExitCode())
			return nil
		}
	}

	client, err := GetAPIClient()
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	req := api.CreateServiceRequest{
		Name:         serviceName,
		GitRepo:      serviceGitRepo,
		GitRef:       serviceGitRef,
		FlakeOutput:  serviceFlakeOut,
		FlakeURI:     serviceFlakeURI,
		Image:        serviceImage,
		ResourceTier: serviceTier,
		Replicas:     serviceReplicas,
	}

	// Handle build strategy for git repos
	if serviceGitRepo != "" {
		if serviceAutoDetect {
			// Auto-detection flow
			detectedStrategy, err := runAutoDetection(cmd, client, serviceGitRepo)
			if err != nil {
				PrintError(err)
				os.Exit(errors.GetExitCode(err))
				return nil
			}
			if detectedStrategy != "" {
				req.BuildStrategy = api.BuildStrategy(detectedStrategy)
			}
		} else if serviceBuildStrategy != "" {
			// Explicit strategy specified
			req.BuildStrategy = api.BuildStrategy(serviceBuildStrategy)
		} else if IsTTY() && !jsonOutput {
			// Interactive mode: prompt for strategy selection
			selectedStrategy, err := promptBuildStrategySelection()
			if err != nil {
				PrintError(err)
				os.Exit(errors.GetExitCode(err))
				return nil
			}
			if selectedStrategy != "" {
				req.BuildStrategy = api.BuildStrategy(selectedStrategy)
			}
		}
		// If not TTY and no strategy specified, default to "flake" (server default)

		// Build config from flags or interactive prompts
		buildConfig := buildConfigFromFlags()
		if buildConfig != nil || (IsTTY() && !jsonOutput && req.BuildStrategy != "" && req.BuildStrategy != api.BuildStrategyFlake) {
			if buildConfig == nil {
				buildConfig = &api.BuildConfig{}
			}
			// Prompt for strategy-specific config if in interactive mode
			if IsTTY() && !jsonOutput {
				promptBuildConfig(req.BuildStrategy, buildConfig)
			}
			// Only set build config if it has any values
			if hasBuildConfigValues(buildConfig) {
				req.BuildConfig = buildConfig
			}
		}
	}

	// Parse depends-on flag
	if serviceDependsOn != "" {
		deps := strings.Split(serviceDependsOn, ",")
		for i, dep := range deps {
			deps[i] = strings.TrimSpace(dep)
		}
		req.DependsOn = deps
	}

	service, err := client.CreateService(cmd.Context(), appName, req)
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	if jsonOutput {
		PrintOutput(GetFormatter().FormatServiceJSON(service))
	} else {
		fmt.Printf("Service '%s' added to app '%s' successfully!\n", service.Name, appName)
		if req.BuildStrategy != "" {
			fmt.Printf("Build strategy: %s\n", req.BuildStrategy)
		}
		PrintOutput(GetFormatter().FormatServiceDetail(service))
	}
	return nil
}

// runAutoDetection performs auto-detection of build strategy and displays results for confirmation.
func runAutoDetection(cmd *cobra.Command, client api.Client, gitRepo string) (string, error) {
	fmt.Printf("Detecting build strategy for %s...\n", gitRepo)

	result, err := client.DetectBuildStrategy(cmd.Context(), gitRepo)
	if err != nil {
		return "", err
	}

	// Display detection results
	fmt.Println()
	fmt.Println("Detection Results:")
	fmt.Printf("  Strategy:    %s\n", result.Strategy)
	if result.Framework != "" {
		fmt.Printf("  Framework:   %s\n", result.Framework)
	}
	if result.Version != "" {
		fmt.Printf("  Version:     %s\n", result.Version)
	}
	fmt.Printf("  Build Type:  %s\n", result.RecommendedBuildType)
	fmt.Printf("  Confidence:  %.0f%%\n", result.Confidence*100)

	if len(result.EntryPoints) > 0 {
		fmt.Printf("  Entry Points: %s\n", strings.Join(result.EntryPoints, ", "))
	}

	if len(result.Warnings) > 0 {
		fmt.Println()
		fmt.Println("Warnings:")
		for _, w := range result.Warnings {
			fmt.Printf("  - %s\n", w)
		}
	}

	fmt.Println()

	// In non-TTY mode or JSON output, just use the detected strategy
	if !IsTTY() || jsonOutput {
		return string(result.Strategy), nil
	}

	// Ask for confirmation
	fmt.Printf("Use detected strategy '%s'? [Y/n]: ", result.Strategy)
	var response string
	fmt.Scanln(&response)
	response = strings.TrimSpace(strings.ToLower(response))

	if response == "" || response == "y" || response == "yes" {
		return string(result.Strategy), nil
	}

	// User declined, return empty to let them specify manually
	fmt.Println("Detection declined. Please specify --build-strategy manually.")
	return "", nil
}

// promptBuildStrategySelection prompts the user to select a build strategy interactively.
func promptBuildStrategySelection() (string, error) {
	descriptions := api.BuildStrategyDescriptions()

	fmt.Println()
	fmt.Println("Select a build strategy:")
	fmt.Println()

	strategies := api.ValidBuildStrategies()
	for i, strategy := range strategies {
		desc := descriptions[strategy]
		fmt.Printf("  %d. %-12s - %s\n", i+1, strategy, desc)
	}

	fmt.Println()
	fmt.Printf("Enter number (1-%d) or strategy name [default: flake]: ", len(strategies))

	var response string
	fmt.Scanln(&response)
	response = strings.TrimSpace(response)

	// Default to flake if empty
	if response == "" {
		return "flake", nil
	}

	// Check if it's a number
	var num int
	if _, err := fmt.Sscanf(response, "%d", &num); err == nil {
		if num >= 1 && num <= len(strategies) {
			return string(strategies[num-1]), nil
		}
		return "", fmt.Errorf("invalid selection: %d (must be 1-%d)", num, len(strategies))
	}

	// Check if it's a valid strategy name
	if api.IsValidBuildStrategy(response) {
		return response, nil
	}

	return "", fmt.Errorf("invalid strategy: %s", response)
}

func runServicesDeploy(cmd *cobra.Command, args []string) error {
	appName := args[0]
	svcName := args[1]

	client, err := GetAPIClient()
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	req := api.DeployServiceRequest{
		GitRef: deployGitRef,
	}

	deployment, err := client.DeployService(cmd.Context(), appName, svcName, req)
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	if jsonOutput {
		PrintOutput(GetFormatter().FormatDeployment(deployment))
	} else {
		fmt.Printf("Deployment triggered for service '%s' in app '%s'\n", svcName, appName)
		fmt.Printf("Deployment ID: %s\n", deployment.ID)
		fmt.Printf("Status: %s\n", deployment.Status)
	}
	return nil
}

func runServicesRemove(cmd *cobra.Command, args []string) error {
	appName := args[0]
	svcName := args[1]

	// Prompt for confirmation if in TTY mode
	if IsTTY() && !jsonOutput {
		fmt.Printf("Are you sure you want to remove service '%s' from app '%s'? [y/N]: ", svcName, appName)
		var response string
		fmt.Scanln(&response)
		response = strings.TrimSpace(strings.ToLower(response))
		if response != "y" && response != "yes" {
			fmt.Println("Removal cancelled.")
			return nil
		}
	}

	client, err := GetAPIClient()
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	if err := client.DeleteService(cmd.Context(), appName, svcName); err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	if jsonOutput {
		fmt.Printf(`{"status": "removed", "app": "%s", "service": "%s"}`, appName, svcName)
		fmt.Println()
	} else {
		fmt.Printf("Service '%s' removed from app '%s' successfully!\n", svcName, appName)
	}
	return nil
}

func runServicesScale(cmd *cobra.Command, args []string) error {
	appName := args[0]
	serviceName := args[1]

	if replicas < 0 {
		cliErr := errors.NewValidationError("replicas", "must be a non-negative integer")
		PrintError(cliErr)
		os.Exit(cliErr.ExitCode())
		return nil
	}

	client, err := GetAPIClient()
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	if err := client.ScaleService(cmd.Context(), appName, serviceName, replicas); err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	if jsonOutput {
		fmt.Printf(`{"status": "scaled", "app": "%s", "service": "%s", "replicas": %d}`, appName, serviceName, replicas)
		fmt.Println()
	} else {
		fmt.Printf("Service '%s' in app '%s' scaled to %d replicas.\n", serviceName, appName, replicas)
	}
	return nil
}

func runServicesRestart(cmd *cobra.Command, args []string) error {
	appName := args[0]
	serviceName := args[1]

	client, err := GetAPIClient()
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	if err := client.RestartService(cmd.Context(), appName, serviceName); err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	if jsonOutput {
		fmt.Printf(`{"status": "restarted", "app": "%s", "service": "%s"}`, appName, serviceName)
		fmt.Println()
	} else {
		fmt.Printf("Service '%s' in app '%s' restarted.\n", serviceName, appName)
	}
	return nil
}

// buildConfigFromFlags creates a BuildConfig from command-line flags.
func buildConfigFromFlags() *api.BuildConfig {
	// Check if any build config flags were set
	if serviceBuildCommand == "" && serviceStartCommand == "" && serviceEntryPoint == "" &&
		serviceBuildTimeout == 0 && serviceGoVersion == "" && serviceNodeVersion == "" &&
		servicePythonVersion == "" && serviceRustEdition == "" && servicePackageManager == "" {
		return nil
	}

	config := &api.BuildConfig{
		BuildCommand:   serviceBuildCommand,
		StartCommand:   serviceStartCommand,
		EntryPoint:     serviceEntryPoint,
		BuildTimeout:   serviceBuildTimeout,
		GoVersion:      serviceGoVersion,
		NodeVersion:    serviceNodeVersion,
		PythonVersion:  servicePythonVersion,
		RustEdition:    serviceRustEdition,
		PackageManager: servicePackageManager,
	}

	return config
}

// hasBuildConfigValues checks if a BuildConfig has any non-zero values.
func hasBuildConfigValues(config *api.BuildConfig) bool {
	if config == nil {
		return false
	}
	return config.BuildCommand != "" || config.StartCommand != "" || config.EntryPoint != "" ||
		config.BuildTimeout != 0 || config.GoVersion != "" || config.NodeVersion != "" ||
		config.PythonVersion != "" || config.RustEdition != "" || config.PackageManager != "" ||
		config.CGOEnabled
}

// promptBuildConfig prompts for strategy-specific configuration options.
func promptBuildConfig(strategy api.BuildStrategy, config *api.BuildConfig) {
	fmt.Println()
	fmt.Println("Build Configuration (press Enter to skip):")
	fmt.Println()

	// Common options
	if config.EntryPoint == "" {
		fmt.Print("  Entry point (e.g., cmd/api): ")
		var response string
		fmt.Scanln(&response)
		config.EntryPoint = strings.TrimSpace(response)
	}

	// Strategy-specific options
	switch strategy {
	case api.BuildStrategyAutoGo:
		promptGoConfig(config)
	case api.BuildStrategyAutoNode:
		promptNodeConfig(config)
	case api.BuildStrategyAutoPython:
		promptPythonConfig(config)
	case api.BuildStrategyAutoRust:
		promptRustConfig(config)
	case api.BuildStrategyDockerfile, api.BuildStrategyNixpacks:
		promptDockerConfig(config)
	}

	// Common build/start commands for non-flake strategies
	if strategy != api.BuildStrategyFlake {
		if config.BuildCommand == "" {
			fmt.Print("  Build command (optional): ")
			var response string
			fmt.Scanln(&response)
			config.BuildCommand = strings.TrimSpace(response)
		}

		if config.StartCommand == "" {
			fmt.Print("  Start command (optional): ")
			var response string
			fmt.Scanln(&response)
			config.StartCommand = strings.TrimSpace(response)
		}
	}
}

// promptGoConfig prompts for Go-specific configuration.
func promptGoConfig(config *api.BuildConfig) {
	if config.GoVersion == "" {
		fmt.Print("  Go version (e.g., 1.21) [auto-detect]: ")
		var response string
		fmt.Scanln(&response)
		config.GoVersion = strings.TrimSpace(response)
	}

	fmt.Print("  Enable CGO? [y/N]: ")
	var response string
	fmt.Scanln(&response)
	response = strings.TrimSpace(strings.ToLower(response))
	config.CGOEnabled = response == "y" || response == "yes"
}

// promptNodeConfig prompts for Node.js-specific configuration.
func promptNodeConfig(config *api.BuildConfig) {
	if config.NodeVersion == "" {
		fmt.Print("  Node.js version (e.g., 20) [auto-detect]: ")
		var response string
		fmt.Scanln(&response)
		config.NodeVersion = strings.TrimSpace(response)
	}

	if config.PackageManager == "" {
		fmt.Print("  Package manager (npm/yarn/pnpm) [auto-detect]: ")
		var response string
		fmt.Scanln(&response)
		response = strings.TrimSpace(strings.ToLower(response))
		if response == "npm" || response == "yarn" || response == "pnpm" {
			config.PackageManager = response
		}
	}
}

// promptPythonConfig prompts for Python-specific configuration.
func promptPythonConfig(config *api.BuildConfig) {
	if config.PythonVersion == "" {
		fmt.Print("  Python version (e.g., 3.11) [auto-detect]: ")
		var response string
		fmt.Scanln(&response)
		config.PythonVersion = strings.TrimSpace(response)
	}
}

// promptRustConfig prompts for Rust-specific configuration.
func promptRustConfig(config *api.BuildConfig) {
	if config.RustEdition == "" {
		fmt.Print("  Rust edition (e.g., 2021) [auto-detect]: ")
		var response string
		fmt.Scanln(&response)
		config.RustEdition = strings.TrimSpace(response)
	}
}

// promptDockerConfig prompts for Dockerfile/Nixpacks-specific configuration.
func promptDockerConfig(config *api.BuildConfig) {
	// For Dockerfile and Nixpacks, we mainly need build and start commands
	// which are handled in the common section
}
