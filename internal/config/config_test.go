package config

import (
	"testing"

	"gopkg.in/yaml.v3"
	"pgregory.net/rapid"
)

// **Feature: narvana-cli-tui, Property 1: Configuration YAML Round-Trip**
// **Validates: Requirements 1.2, 1.4, 1.6**
func TestConfigYAMLRoundTrip(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a valid config with non-empty required fields
		cfg := Config{
			APIURL: rapid.StringMatching(`https?://[a-z][a-z0-9]{2,10}\.[a-z]{2,6}`).Draw(t, "api_url"),
			Token:  rapid.StringMatching(`[a-zA-Z0-9]{16,64}`).Draw(t, "token"),
			TeamID: rapid.StringMatching(`[a-f0-9]{0,36}`).Draw(t, "team_id"),
		}

		// Serialize to YAML
		data, err := yaml.Marshal(&cfg)
		if err != nil {
			t.Fatalf("failed to marshal config: %v", err)
		}

		// Deserialize back
		var parsed Config
		err = yaml.Unmarshal(data, &parsed)
		if err != nil {
			t.Fatalf("failed to unmarshal config: %v", err)
		}

		// Verify equivalence
		if cfg.APIURL != parsed.APIURL {
			t.Errorf("APIURL mismatch: got %q, want %q", parsed.APIURL, cfg.APIURL)
		}
		if cfg.Token != parsed.Token {
			t.Errorf("Token mismatch: got %q, want %q", parsed.Token, cfg.Token)
		}
		if cfg.TeamID != parsed.TeamID {
			t.Errorf("TeamID mismatch: got %q, want %q", parsed.TeamID, cfg.TeamID)
		}
	})
}


// **Feature: narvana-cli-tui, Property 2: Configuration Validation Rejects Missing Required Fields**
// **Validates: Requirements 1.7**
func TestConfigValidationRejectsMissingFields(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a config that is missing at least one required field
		missingAPIURL := rapid.Bool().Draw(t, "missing_api_url")
		missingToken := rapid.Bool().Draw(t, "missing_token")

		// Ensure at least one field is missing
		if !missingAPIURL && !missingToken {
			missingAPIURL = true
		}

		cfg := Config{}

		if !missingAPIURL {
			cfg.APIURL = rapid.StringMatching(`https?://[a-z][a-z0-9]{2,10}\.[a-z]{2,6}`).Draw(t, "api_url")
		}

		if !missingToken {
			cfg.Token = rapid.StringMatching(`[a-zA-Z0-9]{16,64}`).Draw(t, "token")
		}

		// TeamID is optional, so we can set it or not
		if rapid.Bool().Draw(t, "has_team_id") {
			cfg.TeamID = rapid.StringMatching(`[a-f0-9]{0,36}`).Draw(t, "team_id")
		}

		// Validation should fail
		err := cfg.Validate()
		if err == nil {
			t.Errorf("expected validation error for config with missing fields, got nil")
			return
		}

		// Error should be a ValidationError
		validationErr, ok := err.(*ValidationError)
		if !ok {
			t.Errorf("expected ValidationError, got %T", err)
			return
		}

		// Error should indicate which field is missing
		if missingAPIURL && validationErr.Field != "api_url" {
			// If both are missing, api_url is checked first
			if !missingToken || validationErr.Field != "api_url" {
				t.Errorf("expected error for api_url field, got %q", validationErr.Field)
			}
		} else if missingToken && !missingAPIURL && validationErr.Field != "token" {
			t.Errorf("expected error for token field, got %q", validationErr.Field)
		}

		// Error message should be descriptive
		if validationErr.Message == "" {
			t.Errorf("expected non-empty error message")
		}
	})
}

// TestConfigValidationAcceptsValidConfig verifies that valid configs pass validation.
func TestConfigValidationAcceptsValidConfig(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a valid config with all required fields
		cfg := Config{
			APIURL: rapid.StringMatching(`https?://[a-z][a-z0-9]{2,10}\.[a-z]{2,6}`).Draw(t, "api_url"),
			Token:  rapid.StringMatching(`[a-zA-Z0-9]{16,64}`).Draw(t, "token"),
			TeamID: rapid.StringMatching(`[a-f0-9]{0,36}`).Draw(t, "team_id"),
		}

		// Validation should pass
		err := cfg.Validate()
		if err != nil {
			t.Errorf("expected no validation error for valid config, got: %v", err)
		}
	})
}
