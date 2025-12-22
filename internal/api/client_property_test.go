package api

import (
	"encoding/json"
	"reflect"
	"testing"

	"pgregory.net/rapid"
)

// **Feature: tui-api-alignment, Property 7: API Request Serialization Round-Trip**
// **Validates: Requirements 8.1, 8.3**
// For any valid BuildConfig, serializing to JSON and deserializing back SHALL produce
// an equivalent BuildConfig object.
func TestBuildConfigSerializationRoundTrip(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random BuildConfig
		config := generateBuildConfig(t)

		// Serialize to JSON
		jsonBytes, err := json.Marshal(config)
		if err != nil {
			t.Fatalf("Failed to marshal BuildConfig: %v", err)
		}

		// Deserialize back
		var deserialized BuildConfig
		err = json.Unmarshal(jsonBytes, &deserialized)
		if err != nil {
			t.Fatalf("Failed to unmarshal BuildConfig: %v", err)
		}

		// Compare the original and deserialized
		if !reflect.DeepEqual(config, deserialized) {
			t.Fatalf("Round-trip failed:\nOriginal: %+v\nDeserialized: %+v", config, deserialized)
		}
	})
}

// generateBuildConfig generates a random BuildConfig for property testing.
func generateBuildConfig(t *rapid.T) BuildConfig {
	config := BuildConfig{
		BuildCommand: rapid.String().Draw(t, "buildCommand"),
		StartCommand: rapid.String().Draw(t, "startCommand"),
		EntryPoint:   rapid.String().Draw(t, "entryPoint"),
		BuildTimeout: rapid.IntRange(0, 7200).Draw(t, "buildTimeout"),
		GoVersion:    rapid.StringMatching(`1\.(1[89]|2[0-4])`).Draw(t, "goVersion"),
		CGOEnabled:   rapid.Bool().Draw(t, "cgoEnabled"),
		NodeVersion:  rapid.StringMatching(`(1[68]|20|22)`).Draw(t, "nodeVersion"),
		PackageManager: rapid.SampledFrom([]string{"npm", "yarn", "pnpm", ""}).Draw(t, "packageManager"),
		RustEdition:    rapid.SampledFrom([]string{"2018", "2021", "2024", ""}).Draw(t, "rustEdition"),
		PythonVersion:  rapid.StringMatching(`3\.(9|1[0-3])`).Draw(t, "pythonVersion"),
		AutoRetryAsOCI: rapid.Bool().Draw(t, "autoRetryAsOCI"),
	}

	// Optionally add ExtraNixPackages
	if rapid.Bool().Draw(t, "hasExtraNixPackages") {
		numPackages := rapid.IntRange(1, 5).Draw(t, "numPackages")
		config.ExtraNixPackages = make([]string, numPackages)
		for i := 0; i < numPackages; i++ {
			config.ExtraNixPackages[i] = rapid.StringMatching(`[a-z][a-z0-9-]*`).Draw(t, "nixPackage")
		}
	}

	// Optionally add EnvironmentVars
	if rapid.Bool().Draw(t, "hasEnvVars") {
		numVars := rapid.IntRange(1, 5).Draw(t, "numEnvVars")
		config.EnvironmentVars = make(map[string]string, numVars)
		for i := 0; i < numVars; i++ {
			key := rapid.StringMatching(`[A-Z][A-Z0-9_]*`).Draw(t, "envKey")
			value := rapid.String().Draw(t, "envValue")
			config.EnvironmentVars[key] = value
		}
	}

	// Optionally add NextJSOptions
	if rapid.Bool().Draw(t, "hasNextJSOptions") {
		config.NextJSOptions = &NextJSOptions{
			OutputMode:     rapid.SampledFrom([]string{"standalone", "export", "default", ""}).Draw(t, "outputMode"),
			BasePath:       rapid.String().Draw(t, "basePath"),
			AssetPrefix:    rapid.String().Draw(t, "assetPrefix"),
			ImageOptimizer: rapid.Bool().Draw(t, "imageOptimizer"),
		}
	}

	// Optionally add DjangoOptions
	if rapid.Bool().Draw(t, "hasDjangoOptions") {
		config.DjangoOptions = &DjangoOptions{
			SettingsModule: rapid.String().Draw(t, "settingsModule"),
			StaticRoot:     rapid.String().Draw(t, "staticRoot"),
			CollectStatic:  rapid.Bool().Draw(t, "collectStatic"),
			Migrations:     rapid.Bool().Draw(t, "migrations"),
		}
	}

	// Optionally add FastAPIOptions
	if rapid.Bool().Draw(t, "hasFastAPIOptions") {
		config.FastAPIOptions = &FastAPIOptions{
			AppModule: rapid.String().Draw(t, "appModule"),
			Workers:   rapid.IntRange(1, 16).Draw(t, "workers"),
		}
	}

	return config
}

// TestCreateServiceRequestSerializationRoundTrip tests that CreateServiceRequest
// can be serialized and deserialized correctly.
func TestCreateServiceRequestSerializationRoundTrip(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random CreateServiceRequest
		req := generateCreateServiceRequest(t)

		// Serialize to JSON
		jsonBytes, err := json.Marshal(req)
		if err != nil {
			t.Fatalf("Failed to marshal CreateServiceRequest: %v", err)
		}

		// Deserialize back
		var deserialized CreateServiceRequest
		err = json.Unmarshal(jsonBytes, &deserialized)
		if err != nil {
			t.Fatalf("Failed to unmarshal CreateServiceRequest: %v", err)
		}

		// Compare the original and deserialized
		if !reflect.DeepEqual(req, deserialized) {
			t.Fatalf("Round-trip failed:\nOriginal: %+v\nDeserialized: %+v", req, deserialized)
		}
	})
}

// generateCreateServiceRequest generates a random CreateServiceRequest for property testing.
func generateCreateServiceRequest(t *rapid.T) CreateServiceRequest {
	req := CreateServiceRequest{
		Name:         rapid.StringMatching(`[a-z][a-z0-9-]{1,20}`).Draw(t, "name"),
		ResourceTier: rapid.SampledFrom([]string{"nano", "small", "medium", "large", "xlarge", ""}).Draw(t, "resourceTier"),
		Replicas:     rapid.IntRange(0, 10).Draw(t, "replicas"),
	}

	// Choose a source type
	sourceType := rapid.IntRange(0, 2).Draw(t, "sourceType")
	switch sourceType {
	case 0: // Git source
		req.GitRepo = rapid.StringMatching(`github\.com/[a-z]+/[a-z]+`).Draw(t, "gitRepo")
		req.GitRef = rapid.SampledFrom([]string{"main", "master", "develop", ""}).Draw(t, "gitRef")
		req.FlakeOutput = rapid.String().Draw(t, "flakeOutput")
	case 1: // Flake source
		req.FlakeURI = rapid.StringMatching(`github:[a-z]+/[a-z]+#[a-z]+`).Draw(t, "flakeURI")
	case 2: // Image source
		req.Image = rapid.StringMatching(`[a-z]+/[a-z]+:[a-z0-9]+`).Draw(t, "image")
	}

	// Optionally add build strategy
	if rapid.Bool().Draw(t, "hasBuildStrategy") {
		strategies := ValidBuildStrategies()
		req.BuildStrategy = strategies[rapid.IntRange(0, len(strategies)-1).Draw(t, "strategyIndex")]
	}

	// Optionally add build config
	if rapid.Bool().Draw(t, "hasBuildConfig") {
		config := generateBuildConfig(t)
		req.BuildConfig = &config
	}

	// Optionally add ports
	if rapid.Bool().Draw(t, "hasPorts") {
		numPorts := rapid.IntRange(1, 3).Draw(t, "numPorts")
		req.Ports = make([]PortMapping, numPorts)
		for i := 0; i < numPorts; i++ {
			req.Ports[i] = PortMapping{
				ContainerPort: rapid.IntRange(1, 65535).Draw(t, "containerPort"),
				Protocol:      rapid.SampledFrom([]string{"tcp", "udp", ""}).Draw(t, "protocol"),
			}
		}
	}

	// Optionally add health check
	if rapid.Bool().Draw(t, "hasHealthCheck") {
		req.HealthCheck = &HealthCheckConfig{
			Path:            rapid.StringMatching(`/[a-z/]*`).Draw(t, "healthPath"),
			Port:            rapid.IntRange(1, 65535).Draw(t, "healthPort"),
			IntervalSeconds: rapid.IntRange(1, 300).Draw(t, "interval"),
			TimeoutSeconds:  rapid.IntRange(1, 60).Draw(t, "timeout"),
			Retries:         rapid.IntRange(1, 10).Draw(t, "retries"),
		}
	}

	// Optionally add depends_on
	if rapid.Bool().Draw(t, "hasDependsOn") {
		numDeps := rapid.IntRange(1, 3).Draw(t, "numDeps")
		req.DependsOn = make([]string, numDeps)
		for i := 0; i < numDeps; i++ {
			req.DependsOn[i] = rapid.StringMatching(`[a-z][a-z0-9-]{1,10}`).Draw(t, "dependency")
		}
	}

	// Optionally add env vars
	if rapid.Bool().Draw(t, "hasEnvVars") {
		numVars := rapid.IntRange(1, 5).Draw(t, "numEnvVars")
		req.EnvVars = make(map[string]string, numVars)
		for i := 0; i < numVars; i++ {
			key := rapid.StringMatching(`[A-Z][A-Z0-9_]*`).Draw(t, "envKey")
			value := rapid.String().Draw(t, "envValue")
			req.EnvVars[key] = value
		}
	}

	return req
}


// **Feature: tui-api-alignment, Property 9: Detection Result Deserialization**
// **Validates: Requirements 8.4**
// For any valid DetectionResult JSON from the API, deserializing SHALL produce
// a DetectionResult with all fields populated correctly.
func TestDetectionResultDeserialization(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random DetectionResult
		original := generateDetectionResult(t)

		// Serialize to JSON (simulating API response)
		jsonBytes, err := json.Marshal(original)
		if err != nil {
			t.Fatalf("Failed to marshal DetectionResult: %v", err)
		}

		// Deserialize (simulating client receiving API response)
		var deserialized DetectionResult
		err = json.Unmarshal(jsonBytes, &deserialized)
		if err != nil {
			t.Fatalf("Failed to unmarshal DetectionResult: %v", err)
		}

		// Verify all fields are correctly populated
		if deserialized.Strategy != original.Strategy {
			t.Fatalf("Strategy mismatch: expected %v, got %v", original.Strategy, deserialized.Strategy)
		}
		if deserialized.Framework != original.Framework {
			t.Fatalf("Framework mismatch: expected %v, got %v", original.Framework, deserialized.Framework)
		}
		if deserialized.Version != original.Version {
			t.Fatalf("Version mismatch: expected %v, got %v", original.Version, deserialized.Version)
		}
		if deserialized.RecommendedBuildType != original.RecommendedBuildType {
			t.Fatalf("RecommendedBuildType mismatch: expected %v, got %v", original.RecommendedBuildType, deserialized.RecommendedBuildType)
		}
		if deserialized.Confidence != original.Confidence {
			t.Fatalf("Confidence mismatch: expected %v, got %v", original.Confidence, deserialized.Confidence)
		}
		if !reflect.DeepEqual(deserialized.EntryPoints, original.EntryPoints) {
			t.Fatalf("EntryPoints mismatch: expected %v, got %v", original.EntryPoints, deserialized.EntryPoints)
		}
		if !reflect.DeepEqual(deserialized.Warnings, original.Warnings) {
			t.Fatalf("Warnings mismatch: expected %v, got %v", original.Warnings, deserialized.Warnings)
		}
		if !reflect.DeepEqual(deserialized.SuggestedConfig, original.SuggestedConfig) {
			t.Fatalf("SuggestedConfig mismatch: expected %v, got %v", original.SuggestedConfig, deserialized.SuggestedConfig)
		}
	})
}

// generateDetectionResult generates a random DetectionResult for property testing.
func generateDetectionResult(t *rapid.T) DetectionResult {
	result := DetectionResult{
		Strategy:             ValidBuildStrategies()[rapid.IntRange(0, len(ValidBuildStrategies())-1).Draw(t, "strategyIndex")],
		Framework:            rapid.SampledFrom([]string{"generic", "nextjs", "express", "react", "fastify", "django", "fastapi", "flask"}).Draw(t, "framework"),
		Version:              rapid.StringMatching(`[0-9]+\.[0-9]+(\.[0-9]+)?`).Draw(t, "version"),
		RecommendedBuildType: rapid.SampledFrom([]BuildType{BuildTypeOCI, BuildTypePureNix}).Draw(t, "buildType"),
		Confidence:           rapid.Float64Range(0.0, 1.0).Draw(t, "confidence"),
	}

	// Optionally add entry points
	if rapid.Bool().Draw(t, "hasEntryPoints") {
		numEntryPoints := rapid.IntRange(1, 5).Draw(t, "numEntryPoints")
		result.EntryPoints = make([]string, numEntryPoints)
		for i := 0; i < numEntryPoints; i++ {
			result.EntryPoints[i] = rapid.StringMatching(`\./cmd/[a-z]+`).Draw(t, "entryPoint")
		}
	}

	// Optionally add warnings
	if rapid.Bool().Draw(t, "hasWarnings") {
		numWarnings := rapid.IntRange(1, 3).Draw(t, "numWarnings")
		result.Warnings = make([]string, numWarnings)
		for i := 0; i < numWarnings; i++ {
			result.Warnings[i] = rapid.String().Draw(t, "warning")
		}
	}

	// Optionally add suggested config
	if rapid.Bool().Draw(t, "hasSuggestedConfig") {
		result.SuggestedConfig = make(map[string]interface{})
		numConfigs := rapid.IntRange(1, 3).Draw(t, "numConfigs")
		for i := 0; i < numConfigs; i++ {
			key := rapid.StringMatching(`[a-z_]+`).Draw(t, "configKey")
			// Use simple types that JSON can handle
			valueType := rapid.IntRange(0, 2).Draw(t, "valueType")
			switch valueType {
			case 0:
				result.SuggestedConfig[key] = rapid.String().Draw(t, "stringValue")
			case 1:
				result.SuggestedConfig[key] = rapid.Bool().Draw(t, "boolValue")
			case 2:
				result.SuggestedConfig[key] = float64(rapid.IntRange(0, 1000).Draw(t, "intValue"))
			}
		}
	}

	return result
}


// **Feature: tui-api-alignment, Property 8: API Response Deserialization Round-Trip**
// **Validates: Requirements 8.2**
// For any valid Service JSON response from the API, deserializing and re-serializing
// SHALL produce equivalent JSON.
func TestServiceResponseRoundTrip(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random Service
		original := generateService(t)

		// Serialize to JSON (simulating API response)
		jsonBytes, err := json.Marshal(original)
		if err != nil {
			t.Fatalf("Failed to marshal Service: %v", err)
		}

		// Deserialize (simulating client receiving API response)
		var deserialized Service
		err = json.Unmarshal(jsonBytes, &deserialized)
		if err != nil {
			t.Fatalf("Failed to unmarshal Service: %v", err)
		}

		// Re-serialize
		reserializedBytes, err := json.Marshal(deserialized)
		if err != nil {
			t.Fatalf("Failed to re-marshal Service: %v", err)
		}

		// Compare JSON (normalize by unmarshaling both to maps)
		var originalMap, reserializedMap map[string]interface{}
		if err := json.Unmarshal(jsonBytes, &originalMap); err != nil {
			t.Fatalf("Failed to unmarshal original JSON to map: %v", err)
		}
		if err := json.Unmarshal(reserializedBytes, &reserializedMap); err != nil {
			t.Fatalf("Failed to unmarshal reserialized JSON to map: %v", err)
		}

		if !reflect.DeepEqual(originalMap, reserializedMap) {
			t.Fatalf("Round-trip failed:\nOriginal JSON: %s\nReserialized JSON: %s", string(jsonBytes), string(reserializedBytes))
		}
	})
}

// generateService generates a random Service for property testing.
func generateService(t *rapid.T) Service {
	service := Service{
		Name:          rapid.StringMatching(`[a-z][a-z0-9-]{1,20}`).Draw(t, "name"),
		AppName:       rapid.StringMatching(`[a-z][a-z0-9-]{1,20}`).Draw(t, "appName"),
		Status:        ServiceStatus(rapid.SampledFrom([]string{"running", "starting", "stopped", "failed"}).Draw(t, "status")),
		Replicas:      rapid.IntRange(0, 10).Draw(t, "replicas"),
		ReadyReplicas: rapid.IntRange(0, 10).Draw(t, "readyReplicas"),
		ResourceTier:  rapid.SampledFrom([]string{"nano", "small", "medium", "large", "xlarge"}).Draw(t, "resourceTier"),
	}

	// Choose a source type
	sourceType := rapid.IntRange(0, 2).Draw(t, "sourceType")
	switch sourceType {
	case 0: // Git source
		service.SourceType = SourceTypeGit
		service.GitRepo = rapid.StringMatching(`github\.com/[a-z]+/[a-z]+`).Draw(t, "gitRepo")
		service.GitRef = rapid.SampledFrom([]string{"main", "master", "develop"}).Draw(t, "gitRef")
		service.FlakeOutput = rapid.StringMatching(`packages\.[a-z0-9_-]+\.default`).Draw(t, "flakeOutput")
	case 1: // Flake source
		service.SourceType = SourceTypeFlake
		service.FlakeURI = rapid.StringMatching(`github:[a-z]+/[a-z]+#[a-z]+`).Draw(t, "flakeURI")
	case 2: // Image source
		service.SourceType = SourceTypeImage
		service.Image = rapid.StringMatching(`[a-z]+/[a-z]+:[a-z0-9]+`).Draw(t, "image")
	}

	// Optionally add build strategy
	if rapid.Bool().Draw(t, "hasBuildStrategy") {
		strategies := ValidBuildStrategies()
		service.BuildStrategy = strategies[rapid.IntRange(0, len(strategies)-1).Draw(t, "strategyIndex")]
	}

	// Optionally add build config
	if rapid.Bool().Draw(t, "hasBuildConfig") {
		config := generateBuildConfig(t)
		service.BuildConfig = &config
	}

	// Optionally add ports
	if rapid.Bool().Draw(t, "hasPorts") {
		numPorts := rapid.IntRange(1, 3).Draw(t, "numPorts")
		service.Ports = make([]PortMapping, numPorts)
		for i := 0; i < numPorts; i++ {
			service.Ports[i] = PortMapping{
				ContainerPort: rapid.IntRange(1, 65535).Draw(t, "containerPort"),
				Protocol:      rapid.SampledFrom([]string{"tcp", "udp"}).Draw(t, "protocol"),
			}
		}
	}

	// Optionally add health check
	if rapid.Bool().Draw(t, "hasHealthCheck") {
		service.HealthCheck = &HealthCheckConfig{
			Path:            rapid.StringMatching(`/[a-z/]*`).Draw(t, "healthPath"),
			Port:            rapid.IntRange(1, 65535).Draw(t, "healthPort"),
			IntervalSeconds: rapid.IntRange(1, 300).Draw(t, "interval"),
			TimeoutSeconds:  rapid.IntRange(1, 60).Draw(t, "timeout"),
			Retries:         rapid.IntRange(1, 10).Draw(t, "retries"),
		}
	}

	// Optionally add depends_on
	if rapid.Bool().Draw(t, "hasDependsOn") {
		numDeps := rapid.IntRange(1, 3).Draw(t, "numDeps")
		service.DependsOn = make([]string, numDeps)
		for i := 0; i < numDeps; i++ {
			service.DependsOn[i] = rapid.StringMatching(`[a-z][a-z0-9-]{1,10}`).Draw(t, "dependency")
		}
	}

	// Optionally add env vars
	if rapid.Bool().Draw(t, "hasEnvVars") {
		numVars := rapid.IntRange(1, 5).Draw(t, "numEnvVars")
		service.EnvVars = make(map[string]string, numVars)
		for i := 0; i < numVars; i++ {
			key := rapid.StringMatching(`[A-Z][A-Z0-9_]*`).Draw(t, "envKey")
			value := rapid.String().Draw(t, "envValue")
			service.EnvVars[key] = value
		}
	}

	return service
}
