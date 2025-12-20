// Package cmd contains the CLI command definitions.
package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "narvana",
	Short: "Narvana CLI - Deploy and manage applications on Narvana",
	Long: `Narvana CLI is a command-line interface for deploying and managing
applications on the Narvana platform. It provides both traditional CLI
commands and an interactive TUI dashboard.`,
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}
