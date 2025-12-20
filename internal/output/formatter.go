// Package output handles output formatting for the CLI.
package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/narvanalabs/narvana-cli/internal/api"
)

// Format represents the output format type.
type Format string

const (
	FormatTable Format = "table"
	FormatJSON  Format = "json"
)

// Formatter defines the interface for output formatting.
type Formatter interface {
	FormatApps(apps []api.App) string
	FormatApp(app *api.App) string
	FormatDeployment(dep *api.Deployment) string
	FormatServices(services []api.Service) string
	FormatLogs(logs []api.LogEntry) string
	FormatError(err error) string
}

// TableFormatter formats output as human-readable tables.
type TableFormatter struct{}

// NewTableFormatter creates a new table formatter.
func NewTableFormatter() *TableFormatter {
	return &TableFormatter{}
}

// JSONFormatter formats output as JSON.
type JSONFormatter struct {
	indent bool
}

// NewJSONFormatter creates a new JSON formatter.
func NewJSONFormatter(indent bool) *JSONFormatter {
	return &JSONFormatter{indent: indent}
}

// NewFormatter creates a formatter based on the specified format.
func NewFormatter(format Format) Formatter {
	switch format {
	case FormatJSON:
		return NewJSONFormatter(true)
	default:
		return NewTableFormatter()
	}
}


// FormatApps formats a list of applications as a table.
func (f *TableFormatter) FormatApps(apps []api.App) string {
	if len(apps) == 0 {
		return "No applications found."
	}

	var buf bytes.Buffer
	w := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)

	fmt.Fprintln(w, "NAME\tSTATUS\tSERVICES\tLAST DEPLOYED")
	for _, app := range apps {
		lastDeploy := "Never"
		if app.LastDeployAt != nil {
			lastDeploy = formatTimestamp(*app.LastDeployAt)
		}
		fmt.Fprintf(w, "%s\t%s\t%d\t%s\n",
			app.Name,
			app.Status,
			app.ServiceCount,
			lastDeploy,
		)
	}
	w.Flush()
	return strings.TrimSuffix(buf.String(), "\n")
}

// FormatApp formats a single application as a table.
func (f *TableFormatter) FormatApp(app *api.App) string {
	if app == nil {
		return "Application not found."
	}

	var buf bytes.Buffer
	w := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)

	fmt.Fprintf(w, "Name:\t%s\n", app.Name)
	fmt.Fprintf(w, "Status:\t%s\n", app.Status)
	fmt.Fprintf(w, "Git Repo:\t%s\n", app.GitRepo)
	fmt.Fprintf(w, "Services:\t%d\n", app.ServiceCount)
	fmt.Fprintf(w, "Created:\t%s\n", formatTimestamp(app.CreatedAt))
	fmt.Fprintf(w, "Updated:\t%s\n", formatTimestamp(app.UpdatedAt))
	if app.LastDeployAt != nil {
		fmt.Fprintf(w, "Last Deployed:\t%s\n", formatTimestamp(*app.LastDeployAt))
	}
	w.Flush()
	return strings.TrimSuffix(buf.String(), "\n")
}

// FormatDeployment formats a deployment result.
func (f *TableFormatter) FormatDeployment(dep *api.Deployment) string {
	if dep == nil {
		return "Deployment not found."
	}

	var buf bytes.Buffer
	w := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)

	fmt.Fprintf(w, "Deployment ID:\t%s\n", dep.ID)
	fmt.Fprintf(w, "Application:\t%s\n", dep.AppName)
	fmt.Fprintf(w, "Version:\t%s\n", dep.Version)
	fmt.Fprintf(w, "Build Type:\t%s\n", dep.BuildType)
	fmt.Fprintf(w, "Status:\t%s\n", dep.Status)

	if dep.Status == api.DeployStatusSucceeded && dep.URL != "" {
		fmt.Fprintf(w, "URL:\t%s\n", dep.URL)
	}
	if dep.Status == api.DeployStatusFailed && dep.Error != "" {
		fmt.Fprintf(w, "Error:\t%s\n", dep.Error)
	}

	fmt.Fprintf(w, "Created:\t%s\n", formatTimestamp(dep.CreatedAt))
	w.Flush()
	return strings.TrimSuffix(buf.String(), "\n")
}

// FormatServices formats a list of services as a table.
func (f *TableFormatter) FormatServices(services []api.Service) string {
	if len(services) == 0 {
		return "No services found."
	}

	var buf bytes.Buffer
	w := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)

	fmt.Fprintln(w, "NAME\tSTATUS\tREPLICAS\tRESOURCE TIER")
	for _, svc := range services {
		fmt.Fprintf(w, "%s\t%s\t%d/%d\t%s\n",
			svc.Name,
			svc.Status,
			svc.ReadyReplicas,
			svc.Replicas,
			svc.ResourceTier,
		)
	}
	w.Flush()
	return strings.TrimSuffix(buf.String(), "\n")
}

// FormatLogs formats log entries.
func (f *TableFormatter) FormatLogs(logs []api.LogEntry) string {
	if len(logs) == 0 {
		return "No logs found."
	}

	var buf bytes.Buffer
	for _, entry := range logs {
		fmt.Fprintf(&buf, "%s [%s] %s: %s\n",
			entry.Timestamp.Format(time.RFC3339),
			entry.Level,
			entry.Service,
			entry.Message,
		)
	}
	return strings.TrimSuffix(buf.String(), "\n")
}

// FormatError formats an error message.
func (f *TableFormatter) FormatError(err error) string {
	if err == nil {
		return ""
	}

	if cliErr, ok := err.(*api.CLIError); ok {
		var buf bytes.Buffer
		fmt.Fprintf(&buf, "Error: %s", cliErr.Message)
		if cliErr.Details != "" {
			fmt.Fprintf(&buf, "\nDetails: %s", cliErr.Details)
		}
		if cliErr.Hint != "" {
			fmt.Fprintf(&buf, "\nHint: %s", cliErr.Hint)
		}
		return buf.String()
	}

	return fmt.Sprintf("Error: %s", err.Error())
}

// formatTimestamp formats a timestamp for display.
func formatTimestamp(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}


// FormatApps formats a list of applications as JSON.
func (f *JSONFormatter) FormatApps(apps []api.App) string {
	return f.toJSON(apps)
}

// FormatApp formats a single application as JSON.
func (f *JSONFormatter) FormatApp(app *api.App) string {
	return f.toJSON(app)
}

// FormatDeployment formats a deployment result as JSON.
func (f *JSONFormatter) FormatDeployment(dep *api.Deployment) string {
	return f.toJSON(dep)
}

// FormatServices formats a list of services as JSON.
func (f *JSONFormatter) FormatServices(services []api.Service) string {
	return f.toJSON(services)
}

// FormatLogs formats log entries as JSON.
func (f *JSONFormatter) FormatLogs(logs []api.LogEntry) string {
	return f.toJSON(logs)
}

// FormatError formats an error as JSON.
func (f *JSONFormatter) FormatError(err error) string {
	if err == nil {
		return "{}"
	}

	errObj := map[string]interface{}{
		"error": err.Error(),
	}

	if cliErr, ok := err.(*api.CLIError); ok {
		errObj["code"] = int(cliErr.Code)
		errObj["message"] = cliErr.Message
		if cliErr.Details != "" {
			errObj["details"] = cliErr.Details
		}
		if cliErr.Hint != "" {
			errObj["hint"] = cliErr.Hint
		}
	}

	return f.toJSON(errObj)
}

// toJSON converts a value to JSON string.
func (f *JSONFormatter) toJSON(v interface{}) string {
	var data []byte
	var err error

	if f.indent {
		data, err = json.MarshalIndent(v, "", "  ")
	} else {
		data, err = json.Marshal(v)
	}

	if err != nil {
		return fmt.Sprintf(`{"error": "failed to marshal JSON: %s"}`, err.Error())
	}
	return string(data)
}

// Ensure implementations satisfy the Formatter interface.
var (
	_ Formatter = (*TableFormatter)(nil)
	_ Formatter = (*JSONFormatter)(nil)
)
