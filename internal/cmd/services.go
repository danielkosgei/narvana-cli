// Package cmd contains the CLI command definitions.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/narvanalabs/narvana-cli/internal/errors"
)

var servicesCmd = &cobra.Command{
	Use:   "services",
	Short: "Manage application services",
	Long:  `List, scale, and restart services within an application.`,
}

var servicesListCmd = &cobra.Command{
	Use:   "list <app>",
	Short: "List services for an application",
	Long:  `Display all services for the specified application with their status, replica count, and resource tier.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runServicesList,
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

// Flags for scale command
var replicas int

func init() {
	rootCmd.AddCommand(servicesCmd)
	servicesCmd.AddCommand(servicesListCmd)
	servicesCmd.AddCommand(servicesScaleCmd)
	servicesCmd.AddCommand(servicesRestartCmd)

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

	PrintOutput(GetFormatter().FormatServices(services))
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
