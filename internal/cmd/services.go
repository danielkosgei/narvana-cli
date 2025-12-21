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

Examples:
  # Add a service from a git repository
  narvana services add myapp --name api --git-repo github.com/company/backend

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
	serviceName      string
	serviceGitRepo   string
	serviceGitRef    string
	serviceFlakeOut  string
	serviceFlakeURI  string
	serviceImage     string
	serviceDependsOn string
	serviceTier      string
	serviceReplicas  int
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
		PrintOutput(GetFormatter().FormatServiceDetail(service))
	}
	return nil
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
