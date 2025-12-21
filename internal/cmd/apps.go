// Package cmd contains the CLI command definitions.
package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/narvanalabs/narvana-cli/internal/api"
	"github.com/narvanalabs/narvana-cli/internal/errors"
	"github.com/narvanalabs/narvana-cli/internal/validation"
)

var appsCmd = &cobra.Command{
	Use:   "apps",
	Short: "Manage applications",
	Long:  `Create, list, and manage applications on the Narvana platform.`,
}

var appsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all applications",
	Long:  `Display all applications with their status, service count, and last deployment time.`,
	RunE:  runAppsList,
}

var appsCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new application",
	Long: `Create a new application with the specified name.

After creating an app, add services using 'narvana services add'.

Examples:
  # Create an app with OCI build type
  narvana apps create myapp --build-type oci

  # Create an app with pure-nix build type
  narvana apps create myapp --build-type pure-nix`,
	Args: cobra.ExactArgs(1),
	RunE: runAppsCreate,
}

var appsInfoCmd = &cobra.Command{
	Use:   "info <name>",
	Short: "Show application details",
	Long:  `Display detailed information about an application including services and configuration.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runAppsInfo,
}

var appsDeleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "Delete an application",
	Long:  `Delete an application after confirmation.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runAppsDelete,
}

// Flags for apps create
var (
	appBuildType string
)

func init() {
	rootCmd.AddCommand(appsCmd)
	appsCmd.AddCommand(appsListCmd)
	appsCmd.AddCommand(appsCreateCmd)
	appsCmd.AddCommand(appsInfoCmd)
	appsCmd.AddCommand(appsDeleteCmd)

	// Flags for create command
	appsCreateCmd.Flags().StringVar(&appBuildType, "build-type", "", "Build type: 'oci' or 'pure-nix' (required)")
	appsCreateCmd.MarkFlagRequired("build-type")
}


func runAppsList(cmd *cobra.Command, args []string) error {
	client, err := GetAPIClient()
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	apps, err := client.ListApps(cmd.Context())
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	PrintOutput(GetFormatter().FormatApps(apps))
	return nil
}

func runAppsCreate(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Validate application name
	if err := validation.ValidateAppName(name); err != nil {
		cliErr := errors.NewValidationError("name", err.Error())
		PrintError(cliErr)
		os.Exit(cliErr.ExitCode())
		return nil
	}

	// Validate build type
	var bt api.BuildType
	switch appBuildType {
	case "oci":
		bt = api.BuildTypeOCI
	case "pure-nix":
		bt = api.BuildTypePureNix
	default:
		cliErr := errors.NewValidationError("build-type", "must be 'oci' or 'pure-nix'")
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

	req := api.CreateAppRequest{
		Name:      name,
		BuildType: bt,
	}

	app, err := client.CreateApp(cmd.Context(), req)
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	if jsonOutput {
		PrintOutput(GetFormatter().FormatApp(app))
	} else {
		fmt.Printf("Application '%s' created successfully!\n", app.Name)
		fmt.Println("Next step: Add services using 'narvana services add'")
		PrintOutput(GetFormatter().FormatApp(app))
	}
	return nil
}

func runAppsInfo(cmd *cobra.Command, args []string) error {
	name := args[0]

	client, err := GetAPIClient()
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	app, err := client.GetApp(cmd.Context(), name)
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	PrintOutput(GetFormatter().FormatApp(app))
	return nil
}

func runAppsDelete(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Prompt for confirmation if in TTY mode
	if IsTTY() && !jsonOutput {
		reader := bufio.NewReader(os.Stdin)
		fmt.Printf("Are you sure you want to delete application '%s'? [y/N]: ", name)
		response, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("failed to read response: %w", err)
		}
		response = strings.TrimSpace(strings.ToLower(response))
		if response != "y" && response != "yes" {
			fmt.Println("Deletion cancelled.")
			return nil
		}
	}

	client, err := GetAPIClient()
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	if err := client.DeleteApp(cmd.Context(), name); err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	if jsonOutput {
		fmt.Printf(`{"status": "deleted", "name": "%s"}`, name)
		fmt.Println()
	} else {
		fmt.Printf("Application '%s' deleted successfully!\n", name)
	}
	return nil
}
