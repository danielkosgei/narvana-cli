// Package output handles output formatting for the CLI.
package output

import (
	"fmt"
	"sort"
	"time"

	"github.com/narvanalabs/narvana-cli/internal/api"
)

// ANSI color codes for log levels
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
	colorGray   = "\033[90m"
)

// LogLevelColor returns the ANSI color code for a given log level.
// info: default (no color), warn: yellow, error: red, debug: gray
func LogLevelColor(level string) string {
	switch level {
	case "error":
		return colorRed
	case "warn", "warning":
		return colorYellow
	case "debug":
		return colorGray
	default:
		return "" // info uses default color
	}
}

// FormatLogEntryWithColor formats a single log entry with ANSI color coding based on log level.
// Format: TIMESTAMP [LEVEL] SOURCE: MESSAGE
func FormatLogEntryWithColor(entry api.LogEntry) string {
	color := LogLevelColor(entry.Level)
	timestamp := entry.Timestamp.Format(time.RFC3339)

	// Use Source if Service is empty (control-plane uses Source field)
	source := entry.Service
	if source == "" {
		source = entry.Source
	}
	if source == "" {
		source = "-"
	}

	if color != "" {
		return fmt.Sprintf("%s%s [%s] %s: %s%s",
			color,
			timestamp,
			entry.Level,
			source,
			entry.Message,
			colorReset,
		)
	}

	return fmt.Sprintf("%s [%s] %s: %s",
		timestamp,
		entry.Level,
		source,
		entry.Message,
	)
}

// FilterLogsByService filters a list of log entries to only include entries
// from the specified service/source. If serviceName is empty, all entries are returned.
func FilterLogsByService(logs []api.LogEntry, serviceName string) []api.LogEntry {
	if serviceName == "" {
		return logs
	}

	filtered := make([]api.LogEntry, 0)
	for _, entry := range logs {
		// Check both Service and Source fields
		if entry.Service == serviceName || entry.Source == serviceName {
			filtered = append(filtered, entry)
		}
	}
	return filtered
}

// TailLogs returns the N most recent log entries by timestamp.
// If n <= 0, all entries are returned (sorted chronologically).
// If n >= len(logs), all entries are returned (sorted chronologically).
// The returned entries are sorted by timestamp (oldest first).
func TailLogs(logs []api.LogEntry, n int) []api.LogEntry {
	if len(logs) == 0 {
		return logs
	}

	// Create a copy to avoid modifying the original slice
	sorted := make([]api.LogEntry, len(logs))
	copy(sorted, logs)

	// Sort by timestamp descending (most recent first)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Timestamp.After(sorted[j].Timestamp)
	})

	// Determine how many entries to take
	count := len(sorted)
	if n > 0 && n < len(sorted) {
		count = n
	}

	// Take the first 'count' entries (most recent)
	result := sorted[:count]

	// Sort back to chronological order (oldest first)
	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp.Before(result[j].Timestamp)
	})

	return result
}
