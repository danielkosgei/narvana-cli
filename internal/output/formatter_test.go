package output

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/narvanalabs/narvana-cli/internal/api"
	"pgregory.net/rapid"
)

// Generators for property-based testing

func genAppStatus(t *rapid.T) api.AppStatus {
	statuses := []api.AppStatus{
		api.AppStatusRunning,
		api.AppStatusDeploying,
		api.AppStatusStopped,
		api.AppStatusFailed,
	}
	return statuses[rapid.IntRange(0, len(statuses)-1).Draw(t, "status_idx")]
}

func genApp(t *rapid.T) api.App {
	name := rapid.StringMatching(`[a-z][a-z0-9-]{0,20}`).Draw(t, "name")
	hasLastDeploy := rapid.Bool().Draw(t, "has_last_deploy")

	app := api.App{
		ID:           rapid.StringMatching(`[a-f0-9]{8}`).Draw(t, "id"),
		Name:         name,
		Status:       genAppStatus(t),
		ServiceCount: rapid.IntRange(0, 10).Draw(t, "service_count"),
		CreatedAt:    time.Now().Add(-time.Duration(rapid.IntRange(1, 1000).Draw(t, "created_hours")) * time.Hour),
		UpdatedAt:    time.Now().Add(-time.Duration(rapid.IntRange(0, 100).Draw(t, "updated_hours")) * time.Hour),
	}

	if hasLastDeploy {
		lastDeploy := time.Now().Add(-time.Duration(rapid.IntRange(0, 50).Draw(t, "deploy_hours")) * time.Hour)
		app.LastDeployAt = &lastDeploy
	}

	return app
}

func genDeploymentStatus(t *rapid.T) api.DeploymentStatus {
	statuses := []api.DeploymentStatus{
		api.DeployStatusPending,
		api.DeployStatusBuilding,
		api.DeployStatusDeploying,
		api.DeployStatusSucceeded,
		api.DeployStatusFailed,
	}
	return statuses[rapid.IntRange(0, len(statuses)-1).Draw(t, "deploy_status_idx")]
}

func genBuildType(t *rapid.T) api.BuildType {
	types := []api.BuildType{api.BuildTypeOCI, api.BuildTypePureNix}
	return types[rapid.IntRange(0, len(types)-1).Draw(t, "build_type_idx")]
}


func genDeployment(t *rapid.T) api.Deployment {
	status := genDeploymentStatus(t)
	dep := api.Deployment{
		ID:        rapid.StringMatching(`[a-f0-9]{8}`).Draw(t, "deploy_id"),
		AppName:   rapid.StringMatching(`[a-z][a-z0-9-]{0,20}`).Draw(t, "app_name"),
		Version:   rapid.StringMatching(`v[0-9]+\.[0-9]+\.[0-9]+`).Draw(t, "version"),
		BuildType: genBuildType(t),
		Status:    status,
		CreatedAt: time.Now().Add(-time.Duration(rapid.IntRange(0, 100).Draw(t, "created_hours")) * time.Hour),
	}

	if status == api.DeployStatusSucceeded {
		dep.URL = "https://" + dep.AppName + ".narvana.app"
	}
	if status == api.DeployStatusFailed {
		dep.Error = rapid.StringMatching(`[a-zA-Z ]{5,50}`).Draw(t, "error_msg")
	}

	return dep
}

func genServiceStatus(t *rapid.T) api.ServiceStatus {
	statuses := []api.ServiceStatus{
		api.ServiceStatusRunning,
		api.ServiceStatusStarting,
		api.ServiceStatusStopped,
		api.ServiceStatusFailed,
	}
	return statuses[rapid.IntRange(0, len(statuses)-1).Draw(t, "svc_status_idx")]
}

func genSourceType(t *rapid.T) api.SourceType {
	sourceTypes := []api.SourceType{
		api.SourceTypeGit,
		api.SourceTypeFlake,
		api.SourceTypeImage,
	}
	return sourceTypes[rapid.IntRange(0, len(sourceTypes)-1).Draw(t, "source_type_idx")]
}

func genService(t *rapid.T) api.Service {
	replicas := rapid.IntRange(1, 10).Draw(t, "replicas")
	sourceType := genSourceType(t)

	svc := api.Service{
		Name:         rapid.StringMatching(`[a-z][a-z0-9-]{0,15}`).Draw(t, "svc_name"),
		AppName:      rapid.StringMatching(`[a-z][a-z0-9-]{0,20}`).Draw(t, "app_name"),
		Status:       genServiceStatus(t),
		Replicas:     replicas,
		ResourceTier: rapid.SampledFrom([]string{"small", "medium", "large"}).Draw(t, "tier"),
		SourceType:   sourceType,
	}

	// Set source based on source type
	switch sourceType {
	case api.SourceTypeGit:
		svc.GitRepo = "github.com/" + rapid.StringMatching(`[a-z]+/[a-z]+`).Draw(t, "git_repo")
		svc.GitRef = rapid.SampledFrom([]string{"main", "develop", "release/v1.0"}).Draw(t, "git_ref")
		svc.FlakeOutput = "packages.x86_64-linux.default"
	case api.SourceTypeFlake:
		svc.FlakeURI = "github:" + rapid.StringMatching(`[a-z]+/[a-z]+`).Draw(t, "flake_uri") + "#default"
	case api.SourceTypeImage:
		svc.Image = "docker.io/" + rapid.StringMatching(`[a-z]+`).Draw(t, "image") + ":latest"
	}

	return svc
}

func genLogLevel(t *rapid.T) api.LogLevel {
	levels := []api.LogLevel{
		api.LogLevelInfo,
		api.LogLevelWarn,
		api.LogLevelError,
		api.LogLevelDebug,
	}
	return levels[rapid.IntRange(0, len(levels)-1).Draw(t, "log_level_idx")]
}

func genLogEntry(t *rapid.T) api.LogEntry {
	return api.LogEntry{
		Timestamp: time.Now().Add(-time.Duration(rapid.IntRange(0, 1000).Draw(t, "log_hours")) * time.Hour),
		Service:   rapid.StringMatching(`[a-z][a-z0-9-]{0,15}`).Draw(t, "log_service"),
		Level:     genLogLevel(t),
		Message:   rapid.StringMatching(`[a-zA-Z0-9 ]{1,100}`).Draw(t, "log_message"),
	}
}


// **Feature: narvana-cli-tui, Property 5: JSON Output Round-Trip**
// **Validates: Requirements 2.5, 6.1, 6.6**
func TestJSONOutputRoundTrip_Apps(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate random apps
		numApps := rapid.IntRange(0, 10).Draw(t, "num_apps")
		apps := make([]api.App, numApps)
		for i := 0; i < numApps; i++ {
			apps[i] = genApp(t)
		}

		// Serialize to JSON
		formatter := NewJSONFormatter(false)
		jsonStr := formatter.FormatApps(apps)

		// Parse back
		var parsed []api.App
		err := json.Unmarshal([]byte(jsonStr), &parsed)
		if err != nil {
			t.Fatalf("failed to parse JSON: %v", err)
		}

		// Verify equivalence
		if len(parsed) != len(apps) {
			t.Fatalf("length mismatch: got %d, want %d", len(parsed), len(apps))
		}

		for i := range apps {
			if parsed[i].ID != apps[i].ID {
				t.Errorf("app[%d].ID mismatch: got %s, want %s", i, parsed[i].ID, apps[i].ID)
			}
			if parsed[i].Name != apps[i].Name {
				t.Errorf("app[%d].Name mismatch: got %s, want %s", i, parsed[i].Name, apps[i].Name)
			}
			if parsed[i].Status != apps[i].Status {
				t.Errorf("app[%d].Status mismatch: got %s, want %s", i, parsed[i].Status, apps[i].Status)
			}
			if parsed[i].ServiceCount != apps[i].ServiceCount {
				t.Errorf("app[%d].ServiceCount mismatch: got %d, want %d", i, parsed[i].ServiceCount, apps[i].ServiceCount)
			}
		}
	})
}

// **Feature: narvana-cli-tui, Property 5: JSON Output Round-Trip**
// **Validates: Requirements 2.5, 6.1, 6.6**
func TestJSONOutputRoundTrip_Deployment(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		dep := genDeployment(t)

		// Serialize to JSON
		formatter := NewJSONFormatter(false)
		jsonStr := formatter.FormatDeployment(&dep)

		// Parse back
		var parsed api.Deployment
		err := json.Unmarshal([]byte(jsonStr), &parsed)
		if err != nil {
			t.Fatalf("failed to parse JSON: %v", err)
		}

		// Verify key fields
		if parsed.ID != dep.ID {
			t.Errorf("ID mismatch: got %s, want %s", parsed.ID, dep.ID)
		}
		if parsed.AppName != dep.AppName {
			t.Errorf("AppName mismatch: got %s, want %s", parsed.AppName, dep.AppName)
		}
		if parsed.Status != dep.Status {
			t.Errorf("Status mismatch: got %s, want %s", parsed.Status, dep.Status)
		}
		if parsed.URL != dep.URL {
			t.Errorf("URL mismatch: got %s, want %s", parsed.URL, dep.URL)
		}
		if parsed.Error != dep.Error {
			t.Errorf("Error mismatch: got %s, want %s", parsed.Error, dep.Error)
		}
	})
}

// **Feature: narvana-cli-tui, Property 5: JSON Output Round-Trip**
// **Validates: Requirements 2.5, 6.1, 6.6**
func TestJSONOutputRoundTrip_Services(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		numServices := rapid.IntRange(0, 10).Draw(t, "num_services")
		services := make([]api.Service, numServices)
		for i := 0; i < numServices; i++ {
			services[i] = genService(t)
		}

		// Serialize to JSON
		formatter := NewJSONFormatter(false)
		jsonStr := formatter.FormatServices(services)

		// Parse back
		var parsed []api.Service
		err := json.Unmarshal([]byte(jsonStr), &parsed)
		if err != nil {
			t.Fatalf("failed to parse JSON: %v", err)
		}

		// Verify equivalence
		if len(parsed) != len(services) {
			t.Fatalf("length mismatch: got %d, want %d", len(parsed), len(services))
		}

		for i := range services {
			if parsed[i].Name != services[i].Name {
				t.Errorf("service[%d].Name mismatch: got %s, want %s", i, parsed[i].Name, services[i].Name)
			}
			if parsed[i].Status != services[i].Status {
				t.Errorf("service[%d].Status mismatch: got %s, want %s", i, parsed[i].Status, services[i].Status)
			}
			if parsed[i].Replicas != services[i].Replicas {
				t.Errorf("service[%d].Replicas mismatch: got %d, want %d", i, parsed[i].Replicas, services[i].Replicas)
			}
			if parsed[i].ResourceTier != services[i].ResourceTier {
				t.Errorf("service[%d].ResourceTier mismatch: got %s, want %s", i, parsed[i].ResourceTier, services[i].ResourceTier)
			}
		}
	})
}

// **Feature: narvana-cli-tui, Property 5: JSON Output Round-Trip**
// **Validates: Requirements 2.5, 6.1, 6.6**
func TestJSONOutputRoundTrip_Logs(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		numLogs := rapid.IntRange(0, 20).Draw(t, "num_logs")
		logs := make([]api.LogEntry, numLogs)
		for i := 0; i < numLogs; i++ {
			logs[i] = genLogEntry(t)
		}

		// Serialize to JSON
		formatter := NewJSONFormatter(false)
		jsonStr := formatter.FormatLogs(logs)

		// Parse back
		var parsed []api.LogEntry
		err := json.Unmarshal([]byte(jsonStr), &parsed)
		if err != nil {
			t.Fatalf("failed to parse JSON: %v", err)
		}

		// Verify equivalence
		if len(parsed) != len(logs) {
			t.Fatalf("length mismatch: got %d, want %d", len(parsed), len(logs))
		}

		for i := range logs {
			if parsed[i].Service != logs[i].Service {
				t.Errorf("log[%d].Service mismatch: got %s, want %s", i, parsed[i].Service, logs[i].Service)
			}
			if parsed[i].Level != logs[i].Level {
				t.Errorf("log[%d].Level mismatch: got %s, want %s", i, parsed[i].Level, logs[i].Level)
			}
			if parsed[i].Message != logs[i].Message {
				t.Errorf("log[%d].Message mismatch: got %s, want %s", i, parsed[i].Message, logs[i].Message)
			}
		}
	})
}


// **Feature: narvana-cli-tui, Property 4: Application List Formatting Contains Required Fields**
// **Validates: Requirements 2.2, 6.5**
func TestAppListFormattingContainsRequiredFields(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate at least one app to ensure we have output
		numApps := rapid.IntRange(1, 10).Draw(t, "num_apps")
		apps := make([]api.App, numApps)
		for i := 0; i < numApps; i++ {
			apps[i] = genApp(t)
		}

		// Format as table
		formatter := NewTableFormatter()
		output := formatter.FormatApps(apps)

		// Verify each app's required fields are present
		for _, app := range apps {
			// Name must be present
			if !strings.Contains(output, app.Name) {
				t.Errorf("output missing app name: %s", app.Name)
			}

			// Status must be present
			if !strings.Contains(output, string(app.Status)) {
				t.Errorf("output missing app status: %s", app.Status)
			}

			// Service count must be present (as a string)
			serviceCountStr := strings.TrimSpace(strings.Split(output, app.Name)[1])
			if !strings.Contains(serviceCountStr, fmt.Sprintf("%d", app.ServiceCount)) {
				// Check if service count appears anywhere in the line
				found := false
				for _, line := range strings.Split(output, "\n") {
					if strings.Contains(line, app.Name) && strings.Contains(line, fmt.Sprintf("%d", app.ServiceCount)) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("output missing service count %d for app %s", app.ServiceCount, app.Name)
				}
			}

			// Timestamp must be present (either "Never" or formatted date)
			if app.LastDeployAt != nil {
				formattedTime := formatTimestamp(*app.LastDeployAt)
				if !strings.Contains(output, formattedTime) {
					t.Errorf("output missing last deploy timestamp for app %s", app.Name)
				}
			} else {
				// For apps without last deploy, "Never" should appear in their row
				found := false
				for _, line := range strings.Split(output, "\n") {
					if strings.Contains(line, app.Name) && strings.Contains(line, "Never") {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("output missing 'Never' for app %s without last deploy", app.Name)
				}
			}
		}
	})
}

// **Feature: narvana-cli-tui, Property 6: Deployment Output Contains Required Information**
// **Validates: Requirements 3.4, 3.5**
func TestDeploymentOutputContainsRequiredInfo(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		dep := genDeployment(t)

		// Format as table
		formatter := NewTableFormatter()
		output := formatter.FormatDeployment(&dep)

		// For succeeded deployments, URL must be present
		if dep.Status == api.DeployStatusSucceeded && dep.URL != "" {
			if !strings.Contains(output, dep.URL) {
				t.Errorf("succeeded deployment output missing URL: %s", dep.URL)
			}
		}

		// For failed deployments, error must be present
		if dep.Status == api.DeployStatusFailed && dep.Error != "" {
			if !strings.Contains(output, dep.Error) {
				t.Errorf("failed deployment output missing error: %s", dep.Error)
			}
		}
	})
}

// **Feature: narvana-cli-tui, Property 14: Service Formatting Contains Required Fields**
// **Validates: Requirements 8.4**
func TestServiceFormattingContainsRequiredFields(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate at least one service
		numServices := rapid.IntRange(1, 10).Draw(t, "num_services")
		services := make([]api.Service, numServices)
		for i := 0; i < numServices; i++ {
			services[i] = genService(t)
		}

		// Format as table
		formatter := NewTableFormatter()
		output := formatter.FormatServices(services)

		// Verify each service's required fields are present
		for _, svc := range services {
			// Name must be present
			if !strings.Contains(output, svc.Name) {
				t.Errorf("output missing service name: %s", svc.Name)
			}

			// Replica count must be present
			replicaStr := fmt.Sprintf("%d", svc.Replicas)
			if !strings.Contains(output, replicaStr) {
				t.Errorf("output missing replica count %s for service %s", replicaStr, svc.Name)
			}

			// Resource tier must be present
			if !strings.Contains(output, svc.ResourceTier) {
				t.Errorf("output missing resource tier %s for service %s", svc.ResourceTier, svc.Name)
			}

			// Source type must be present (git, flake, or image)
			sourceTypeStr := string(svc.SourceType)
			if !strings.Contains(output, sourceTypeStr) {
				t.Errorf("output missing source type %s for service %s", sourceTypeStr, svc.Name)
			}
		}
	})
}
