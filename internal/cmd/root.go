// Package cmd contains the CLI command definitions.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"golang.org/x/term"

	"github.com/narvanalabs/narvana-cli/internal/api"
	"github.com/narvanalabs/narvana-cli/internal/config"
	"github.com/narvanalabs/narvana-cli/internal/output"
	"github.com/narvanalabs/narvana-cli/internal/tui"
)

var (
	// Global flags
	jsonOutput bool
	configFile string

	// Shared state
	cfgManager *config.Manager
	apiClient  api.Client
	formatter  output.Formatter

	// TTY detection
	isTTY bool
)

var rootCmd = &cobra.Command{
	Use:   "narvana",
	Short: "Narvana CLI - Deploy and manage applications on Narvana",
	Long: `Narvana CLI is a command-line interface for deploying and managing
applications on the Narvana platform. It provides both traditional CLI
commands and an interactive TUI dashboard.

Run without subcommands to launch the interactive TUI dashboard.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Detect TTY mode for interactive features
		isTTY = term.IsTerminal(int(os.Stdout.Fd()))

		// Set up formatter based on --json flag
		if jsonOutput {
			formatter = output.NewJSONFormatter(true)
		} else {
			formatter = output.NewTableFormatter()
		}

		// Initialize config manager
		cfgManager = config.NewManager()

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		// When no subcommand is provided, launch TUI dashboard
		// Only launch TUI if we're in a TTY and not requesting JSON output
		if !isTTY || jsonOutput {
			return cmd.Help()
		}

		// Get API client (requires authentication)
		client, err := GetAPIClient()
		if err != nil {
			return fmt.Errorf("failed to initialize: %w\nRun 'narvana login' to authenticate", err)
		}

		// Launch the TUI dashboard
		return tui.Run(client)
	},
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global flags
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output results in JSON format")
	rootCmd.PersistentFlags().StringVar(&configFile, "config", "", "Config file (default is ~/.narvana/config.yaml)")

	// Bind flags to viper
	viper.BindPFlag("json", rootCmd.PersistentFlags().Lookup("json"))
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if configFile != "" {
		viper.SetConfigFile(configFile)
	} else {
		home, err := os.UserHomeDir()
		if err == nil {
			viper.AddConfigPath(home + "/.narvana")
		}
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
	}

	viper.AutomaticEnv()
	viper.SetEnvPrefix("NARVANA")

	// Read config file if it exists (ignore errors for commands that don't need it)
	viper.ReadInConfig()
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

// GetAPIClient returns an initialized API client, loading config if needed.
func GetAPIClient() (api.Client, error) {
	if apiClient != nil {
		return apiClient, nil
	}

	cfg, err := cfgManager.Load()
	if err != nil {
		return nil, fmt.Errorf("not logged in: %w\nRun 'narvana login' to authenticate", err)
	}

	apiClient = api.NewHTTPClient(cfg.APIURL, cfg.Token)
	return apiClient, nil
}

// GetFormatter returns the current output formatter.
func GetFormatter() output.Formatter {
	return formatter
}

// IsTTY returns whether stdout is a terminal.
func IsTTY() bool {
	return isTTY
}

// PrintOutput prints formatted output to stdout.
func PrintOutput(s string) {
	fmt.Println(s)
}

// PrintError prints an error message to stderr.
func PrintError(err error) {
	if formatter != nil {
		fmt.Fprintln(os.Stderr, formatter.FormatError(err))
	} else {
		fmt.Fprintln(os.Stderr, "Error:", err)
	}
}
