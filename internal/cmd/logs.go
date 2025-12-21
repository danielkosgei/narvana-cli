// Package cmd contains the CLI command definitions.
package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/narvanalabs/narvana-cli/internal/api"
	"github.com/narvanalabs/narvana-cli/internal/errors"
	"github.com/narvanalabs/narvana-cli/internal/output"
)

var logsCmd = &cobra.Command{
	Use:   "logs <app>",
	Short: "View application logs",
	Long:  `Display logs from all services of an application.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runLogs,
}

// Flags for logs command
var (
	followLogs  bool
	serviceFilter string
	tailLines   int
)

func init() {
	rootCmd.AddCommand(logsCmd)

	logsCmd.Flags().BoolVarP(&followLogs, "follow", "f", false, "Stream logs in real-time")
	logsCmd.Flags().StringVarP(&serviceFilter, "service", "s", "", "Filter logs by service name")
	logsCmd.Flags().IntVarP(&tailLines, "tail", "n", 0, "Number of recent lines to display")
}

func runLogs(cmd *cobra.Command, args []string) error {
	appName := args[0]

	client, err := GetAPIClient()
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	opts := api.LogOptions{
		Service: serviceFilter,
		Tail:    tailLines,
		Follow:  followLogs,
	}

	if followLogs {
		return streamLogs(cmd, client, appName, opts)
	}

	logs, err := client.GetLogs(cmd.Context(), appName, opts)
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	PrintOutput(GetFormatter().FormatLogs(logs))
	return nil
}

func streamLogs(cmd *cobra.Command, client api.Client, appName string, opts api.LogOptions) error {
	logCh, err := client.StreamLogs(cmd.Context(), appName, opts)
	if err != nil {
		PrintError(err)
		os.Exit(errors.GetExitCode(err))
		return nil
	}

	for entry := range logCh {
		if jsonOutput {
			// Output each log entry as JSON
			fmt.Println(output.NewJSONFormatter(false).FormatLogs([]api.LogEntry{entry}))
		} else {
			// Format with color coding based on log level
			fmt.Println(formatLogEntry(entry))
		}
	}

	return nil
}

// formatLogEntry formats a single log entry with color coding.
func formatLogEntry(entry api.LogEntry) string {
	timestamp := entry.Timestamp.Format(time.RFC3339)
	level := entry.Level

	// Use Source if Service is empty
	source := entry.Service
	if source == "" {
		source = entry.Source
	}
	if source == "" {
		source = "-"
	}

	// Apply ANSI color codes based on log level
	var colorCode string
	switch level {
	case "error":
		colorCode = "\033[31m" // Red
	case "warn", "warning":
		colorCode = "\033[33m" // Yellow
	case "debug":
		colorCode = "\033[90m" // Gray
	default:
		colorCode = "" // Default (no color for info)
	}

	resetCode := "\033[0m"
	if colorCode == "" {
		resetCode = ""
	}

	return fmt.Sprintf("%s%s [%s] %s: %s%s",
		colorCode,
		timestamp,
		level,
		source,
		entry.Message,
		resetCode,
	)
}
