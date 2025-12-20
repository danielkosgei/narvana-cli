// Package config handles CLI configuration management.
package config

import (
	"github.com/spf13/viper"
)

// Config holds the CLI configuration.
type Config struct {
	APIURL string `yaml:"api_url" json:"api_url"`
	Token  string `yaml:"token" json:"token"`
}

// Manager handles configuration loading and saving.
type Manager struct {
	v *viper.Viper
}

// NewManager creates a new configuration manager.
func NewManager() *Manager {
	return &Manager{v: viper.New()}
}
