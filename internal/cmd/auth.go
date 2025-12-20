// Package cmd contains the CLI command definitions.
package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/narvanalabs/narvana-cli/internal/api"
	"github.com/narvanalabs/narvana-cli/internal/config"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with the Narvana platform",
	Long: `Authenticate with the Narvana platform by providing your API URL and token.
Credentials are stored in ~/.narvana/config.yaml.`,
	RunE: runLogin,
}

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove stored credentials",
	Long:  `Remove stored credentials from ~/.narvana/config.yaml.`,
	RunE:  runLogout,
}

func init() {
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(logoutCmd)
}

func runLogin(cmd *cobra.Command, args []string) error {
	reader := bufio.NewReader(os.Stdin)

	// Prompt for API URL
	fmt.Print("API URL: ")
	apiURL, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read API URL: %w", err)
	}
	apiURL = strings.TrimSpace(apiURL)

	if apiURL == "" {
		return fmt.Errorf("API URL is required")
	}

	// Prompt for token
	fmt.Print("Token: ")
	token, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read token: %w", err)
	}
	token = strings.TrimSpace(token)

	if token == "" {
		return fmt.Errorf("token is required")
	}

	// Validate credentials by making a test API call
	client := api.NewHTTPClient(apiURL, token)
	if err := client.ValidateToken(cmd.Context()); err != nil {
		PrintError(err)
		os.Exit(3) // Authentication error exit code
		return nil
	}

	// Save configuration
	cfg := &config.Config{
		APIURL: apiURL,
		Token:  token,
	}

	if err := cfgManager.Save(cfg); err != nil {
		return fmt.Errorf("failed to save configuration: %w", err)
	}

	fmt.Println("Successfully logged in!")
	fmt.Printf("Configuration saved to %s\n", cfgManager.ConfigPath())
	return nil
}

func runLogout(cmd *cobra.Command, args []string) error {
	if err := cfgManager.Clear(); err != nil {
		return fmt.Errorf("failed to clear credentials: %w", err)
	}

	fmt.Println("Successfully logged out!")
	return nil
}
