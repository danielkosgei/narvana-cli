// Package cmd contains the CLI command definitions.
package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/narvanalabs/narvana-cli/internal/api"
	"github.com/narvanalabs/narvana-cli/internal/errors"
)

var deployCmd = &cobra.Command{
	Use:   "deploy <app>",
	Short: "Deploy an application",
	Long:  `Trigger a deployment for the specified application.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runDeploy,
}

var rollbackCmd = &cobra.Command{
	Use:   "rollback <app>",
	Short: "Rollback to a previous deployment",
	Long:  `Revert an application to a previous successful deployment.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runRollback,
}

// Flags for deploy command
var (
	buildType  string
	followDeploy bool
)

// Flags for rollback command
var rollbackVersion string

func init() {
	rootCmd.AddCommand(deployCmd)
	rootCmd.AddCommand(rollbackCmd)

	// Deploy flags
	deployCmd.Flags().StringVar(&buildType, "build-type", "", "Build type: 'oci' or 'pure-nix'")
	deployCmd.Flags().BoolVarP(&followDeploy, "follow", "f", false, "Stream deployment status updates")

	// Rollback flags
	rollbackCmd.Flags().StringVar(&rollbackVersion, "version", "", "Specific version to rollback to")
}


func runDeploy(cmd *cobra.Command, args []string) error {
	appName := args[0]

	client, err := GetAPIClient()
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	opts := api.DeployOptions{}
	if buildType != "" {
		switch buildType {
		case "oci":
			opts.BuildType = api.BuildTypeOCI
		case "pure-nix":
			opts.BuildType = api.BuildTypePureNix
		default:
			cliErr := errors.NewValidationError("build-type", "must be 'oci' or 'pure-nix'")
			PrintError(cliErr)
			os.Exit(cliErr.ExitCode())
			return nil
		}
	}

	deployment, err := client.Deploy(cmd.Context(), appName, opts)
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	if followDeploy {
		return streamDeploymentStatus(cmd, client, appName, deployment.ID)
	}

	PrintOutput(GetFormatter().FormatDeployment(deployment))
	return nil
}

func streamDeploymentStatus(cmd *cobra.Command, client api.Client, appName, deployID string) error {
	if !jsonOutput {
		fmt.Printf("Deploying %s (deployment: %s)...\n", appName, deployID)
	}

	statusCh, err := client.StreamDeploymentStatus(cmd.Context(), appName, deployID)
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	var finalStatus api.DeploymentStatusEvent
	for event := range statusCh {
		finalStatus = event
		if !jsonOutput {
			fmt.Printf("[%s] %s: %s\n", 
				event.Timestamp.Format(time.RFC3339),
				event.Status,
				event.Message,
			)
		}

		// Check for terminal states
		if event.Status == api.DeployStatusSucceeded || event.Status == api.DeployStatusFailed {
			break
		}
	}

	// Print final result
	if finalStatus.Status == api.DeployStatusSucceeded {
		if jsonOutput {
			fmt.Printf(`{"status": "succeeded", "url": "%s"}`, finalStatus.URL)
			fmt.Println()
		} else {
			fmt.Printf("\nDeployment succeeded!\n")
			if finalStatus.URL != "" {
				fmt.Printf("URL: %s\n", finalStatus.URL)
			}
		}
		return nil
	}

	if finalStatus.Status == api.DeployStatusFailed {
		if jsonOutput {
			fmt.Printf(`{"status": "failed", "error": "%s"}`, finalStatus.Error)
			fmt.Println()
		} else {
			fmt.Printf("\nDeployment failed: %s\n", finalStatus.Error)
		}
		os.Exit(1)
		return nil
	}

	return nil
}

func runRollback(cmd *cobra.Command, args []string) error {
	appName := args[0]

	client, err := GetAPIClient()
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	deployment, err := client.Rollback(cmd.Context(), appName, rollbackVersion)
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	if jsonOutput {
		PrintOutput(GetFormatter().FormatDeployment(deployment))
	} else {
		if rollbackVersion != "" {
			fmt.Printf("Rolling back %s to version %s...\n", appName, rollbackVersion)
		} else {
			fmt.Printf("Rolling back %s to previous version...\n", appName)
		}
		PrintOutput(GetFormatter().FormatDeployment(deployment))
	}
	return nil
}
