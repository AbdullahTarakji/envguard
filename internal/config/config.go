// Package config handles project configuration from .envguard.yaml.
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// SecretPatternConfig represents a custom secret pattern.
type SecretPatternConfig struct {
	Name    string `yaml:"name"`
	Pattern string `yaml:"pattern"`
}

// Config represents the .envguard.yaml configuration.
type Config struct {
	EnvFile        string                `yaml:"env_file"`
	SchemaFile     string                `yaml:"schema_file"`
	ScanPaths      []string              `yaml:"scan_paths"`
	IgnorePatterns []string              `yaml:"ignore_patterns"`
	SecretPatterns []SecretPatternConfig  `yaml:"secret_patterns"`
	IgnoreVars     []string              `yaml:"ignore_vars"`
}

// DefaultConfig returns a config with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		EnvFile:    ".env",
		SchemaFile: ".env.schema",
		ScanPaths:  []string{"."},
		IgnorePatterns: []string{
			"node_modules/",
			"vendor/",
			".git/",
			"dist/",
			"build/",
		},
	}
}

// Load reads and parses a .envguard.yaml file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	cfg := DefaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	return cfg, nil
}

// LoadOrDefault tries to load config from the given path, falling back to defaults.
func LoadOrDefault(path string) *Config {
	cfg, err := Load(path)
	if err != nil {
		return DefaultConfig()
	}
	return cfg
}
