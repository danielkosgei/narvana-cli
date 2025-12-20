// Package config handles CLI configuration management.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// Config holds the CLI configuration.
type Config struct {
	APIURL string `yaml:"api_url" json:"api_url"`
	Token  string `yaml:"token" json:"token"`
	TeamID string `yaml:"team_id,omitempty" json:"team_id,omitempty"`
}

// ValidationError represents a configuration validation error.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: %s - %s", e.Field, e.Message)
}

// Manager handles configuration loading and saving.
type Manager struct {
	v          *viper.Viper
	configPath string
}

// NewManager creates a new configuration manager.
func NewManager() *Manager {
	return &Manager{v: viper.New()}
}

// ConfigPath returns the path to the configuration file.
func (m *Manager) ConfigPath() string {
	if m.configPath != "" {
		return m.configPath
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(homeDir, ".narvana", "config.yaml")
}

// Load reads the configuration from the config file.
func (m *Manager) Load() (*Config, error) {
	configPath := m.ConfigPath()
	if configPath == "" {
		return nil, errors.New("unable to determine config path")
	}

	m.v.SetConfigFile(configPath)
	m.v.SetConfigType("yaml")

	if err := m.v.ReadInConfig(); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("config file not found: %s", configPath)
		}
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	cfg := &Config{
		APIURL: m.v.GetString("api_url"),
		Token:  m.v.GetString("token"),
		TeamID: m.v.GetString("team_id"),
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Save writes the configuration to the config file.
func (m *Manager) Save(cfg *Config) error {
	if cfg == nil {
		return errors.New("config cannot be nil")
	}

	configPath := m.ConfigPath()
	if configPath == "" {
		return errors.New("unable to determine config path")
	}

	// Ensure the directory exists
	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Marshal config to YAML
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Write to file with restricted permissions
	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Clear removes the configuration file.
func (m *Manager) Clear() error {
	configPath := m.ConfigPath()
	if configPath == "" {
		return errors.New("unable to determine config path")
	}

	if err := os.Remove(configPath); err != nil {
		if os.IsNotExist(err) {
			return nil // Already cleared
		}
		return fmt.Errorf("failed to remove config file: %w", err)
	}

	return nil
}

// Validate checks that the configuration has all required fields.
func (c *Config) Validate() error {
	if c.APIURL == "" {
		return &ValidationError{
			Field:   "api_url",
			Message: "api_url is required",
		}
	}
	if c.Token == "" {
		return &ValidationError{
			Field:   "token",
			Message: "token is required",
		}
	}
	return nil
}

// MarshalYAML serializes the config to YAML bytes.
func (c *Config) MarshalYAML() ([]byte, error) {
	return yaml.Marshal(c)
}

// UnmarshalYAML deserializes YAML bytes to a config.
func UnmarshalYAML(data []byte) (*Config, error) {
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}
	return &cfg, nil
}
