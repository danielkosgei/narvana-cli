package output

import (
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/narvanalabs/narvana-cli/internal/api"
	"pgregory.net/rapid"
)

// genLogLevelForTest generates a random log level
func genLogLevelForTest(t *rapid.T) api.LogLevel {
	levels := []api.LogLevel{
		api.LogLevelInfo,
		api.LogLevelWarn,
		api.LogLevelError,
		api.LogLevelDebug,
	}
	return levels[rapid.IntRange(0, len(levels)-1).Draw(t, "log_level_idx")]
}

// genLogEntryForTest generates a random log entry
func genLogEntryForTest(t *rapid.T) api.LogEntry {
	return api.LogEntry{
		Timestamp: time.Now().Add(-time.Duration(rapid.IntRange(0, 1000).Draw(t, "log_hours")) * time.Hour),
		Service:   rapid.StringMatching(`[a-z][a-z0-9-]{0,15}`).Draw(t, "log_service"),
		Level:     genLogLevelForTest(t),
		Message:   rapid.StringMatching(`[a-zA-Z0-9 ]{1,100}`).Draw(t, "log_message"),
	}
}

// genLogEntries generates a slice of random log entries
func genLogEntries(t *rapid.T, minCount, maxCount int) []api.LogEntry {
	numLogs := rapid.IntRange(minCount, maxCount).Draw(t, "num_logs")
	logs := make([]api.LogEntry, numLogs)
	for i := 0; i < numLogs; i++ {
		logs[i] = genLogEntryForTest(t)
	}
	return logs
}

// **Feature: narvana-cli-tui, Property 9: Log Level Color Coding**
// **Validates: Requirements 4.5**
func TestLogLevelColorCoding(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		entry := genLogEntryForTest(rt)

		// Format the log entry with color
		output := FormatLogEntryWithColor(entry)

		// Verify the output contains the expected ANSI color codes based on level
		switch entry.Level {
		case api.LogLevelError:
			// Error logs should have red color code
			if !strings.Contains(output, colorRed) {
				rt.Errorf("error log missing red color code: %s", output)
			}
			if !strings.Contains(output, colorReset) {
				rt.Errorf("error log missing color reset code: %s", output)
			}
		case api.LogLevelWarn:
			// Warn logs should have yellow color code
			if !strings.Contains(output, colorYellow) {
				rt.Errorf("warn log missing yellow color code: %s", output)
			}
			if !strings.Contains(output, colorReset) {
				rt.Errorf("warn log missing color reset code: %s", output)
			}
		case api.LogLevelDebug:
			// Debug logs should have gray color code
			if !strings.Contains(output, colorGray) {
				rt.Errorf("debug log missing gray color code: %s", output)
			}
			if !strings.Contains(output, colorReset) {
				rt.Errorf("debug log missing color reset code: %s", output)
			}
		case api.LogLevelInfo:
			// Info logs should NOT have color codes (default)
			if strings.Contains(output, colorRed) || strings.Contains(output, colorYellow) || strings.Contains(output, colorGray) {
				rt.Errorf("info log should not have color codes: %s", output)
			}
		}

		// Verify the output contains the required fields
		if !strings.Contains(output, entry.Service) {
			rt.Errorf("output missing service name: %s", entry.Service)
		}
		if !strings.Contains(output, string(entry.Level)) {
			rt.Errorf("output missing log level: %s", entry.Level)
		}
		if !strings.Contains(output, entry.Message) {
			rt.Errorf("output missing message: %s", entry.Message)
		}
	})
}

// **Feature: narvana-cli-tui, Property 7: Log Filtering by Service**
// **Validates: Requirements 4.3**
func TestLogFilteringByService(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		// Generate logs with multiple services
		logs := genLogEntries(rt, 1, 20)

		// Pick a service to filter by (either from existing logs or a new one)
		useExistingService := rapid.Bool().Draw(rt, "use_existing_service")
		var filterService string

		if useExistingService && len(logs) > 0 {
			// Pick a service from the generated logs
			idx := rapid.IntRange(0, len(logs)-1).Draw(rt, "service_idx")
			filterService = logs[idx].Service
		} else {
			// Generate a new service name that may or may not exist
			filterService = rapid.StringMatching(`[a-z][a-z0-9-]{0,15}`).Draw(rt, "filter_service")
		}

		// Filter the logs
		filtered := FilterLogsByService(logs, filterService)

		// Verify all filtered entries have the correct service
		for _, entry := range filtered {
			if entry.Service != filterService {
				rt.Errorf("filtered entry has wrong service: got %s, want %s", entry.Service, filterService)
			}
		}

		// Verify we didn't miss any entries with the target service
		expectedCount := 0
		for _, entry := range logs {
			if entry.Service == filterService {
				expectedCount++
			}
		}
		if len(filtered) != expectedCount {
			rt.Errorf("filtered count mismatch: got %d, want %d", len(filtered), expectedCount)
		}
	})
}

// **Feature: narvana-cli-tui, Property 8: Log Tail Limiting**
// **Validates: Requirements 4.6**
func TestLogTailLimiting(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		// Generate logs
		logs := genLogEntries(rt, 0, 30)

		// Generate a tail limit
		n := rapid.IntRange(1, 20).Draw(rt, "tail_limit")

		// Apply tail limiting
		result := TailLogs(logs, n)

		// Verify the result has at most N entries
		if len(result) > n {
			rt.Errorf("tail result has too many entries: got %d, want at most %d", len(result), n)
		}

		// Verify the result has the expected number of entries
		expectedLen := n
		if len(logs) < n {
			expectedLen = len(logs)
		}
		if len(result) != expectedLen {
			rt.Errorf("tail result has wrong count: got %d, want %d", len(result), expectedLen)
		}

		// If we have results, verify they are the N most recent
		if len(result) > 0 && len(logs) > 0 {
			// Sort original logs by timestamp descending to find the N most recent
			sortedOriginal := make([]api.LogEntry, len(logs))
			copy(sortedOriginal, logs)
			sort.Slice(sortedOriginal, func(i, j int) bool {
				return sortedOriginal[i].Timestamp.After(sortedOriginal[j].Timestamp)
			})

			// Get the N most recent timestamps
			mostRecentTimestamps := make(map[time.Time]bool)
			for i := 0; i < n && i < len(sortedOriginal); i++ {
				mostRecentTimestamps[sortedOriginal[i].Timestamp] = true
			}

			// Verify all result entries are from the most recent set
			for _, entry := range result {
				if !mostRecentTimestamps[entry.Timestamp] {
					rt.Errorf("tail result contains entry not in most recent %d: %v", n, entry.Timestamp)
				}
			}
		}

		// Verify the result is sorted chronologically (oldest first)
		for i := 1; i < len(result); i++ {
			if result[i].Timestamp.Before(result[i-1].Timestamp) {
				rt.Errorf("tail result not sorted chronologically: entry %d (%v) is before entry %d (%v)",
					i, result[i].Timestamp, i-1, result[i-1].Timestamp)
			}
		}
	})
}

// Test that empty service filter returns all logs
func TestFilterLogsByService_EmptyFilter(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		logs := genLogEntries(rt, 0, 20)

		// Filter with empty service name
		filtered := FilterLogsByService(logs, "")

		// Should return all logs
		if len(filtered) != len(logs) {
			rt.Errorf("empty filter should return all logs: got %d, want %d", len(filtered), len(logs))
		}
	})
}

// Test that TailLogs with n <= 0 returns all logs
func TestTailLogs_ZeroOrNegative(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		logs := genLogEntries(rt, 0, 20)

		// Test with 0
		result := TailLogs(logs, 0)
		if len(result) != len(logs) {
			rt.Errorf("tail with n=0 should return all logs: got %d, want %d", len(result), len(logs))
		}

		// Test with negative
		result = TailLogs(logs, -5)
		if len(result) != len(logs) {
			rt.Errorf("tail with n=-5 should return all logs: got %d, want %d", len(result), len(logs))
		}
	})
}
