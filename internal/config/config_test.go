package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.EnvFile != ".env" {
		t.Errorf("expected .env, got %s", cfg.EnvFile)
	}
	if cfg.SchemaFile != ".env.schema" {
		t.Errorf("expected .env.schema, got %s", cfg.SchemaFile)
	}
	if len(cfg.IgnorePatterns) == 0 {
		t.Error("expected default ignore patterns")
	}
}

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, ".envguard.yaml")
	content := `env_file: .env.local
schema_file: schema.env
scan_paths:
  - src/
  - lib/
ignore_patterns:
  - node_modules/
  - vendor/
secret_patterns:
  - name: custom_token
    pattern: "MYAPP_[A-Z]+_TOKEN"
ignore_vars:
  - PATH
  - HOME
`
	_ = os.WriteFile(cfgPath, []byte(content), 0644)

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.EnvFile != ".env.local" {
		t.Errorf("expected .env.local, got %s", cfg.EnvFile)
	}
	if len(cfg.ScanPaths) != 2 {
		t.Errorf("expected 2 scan paths, got %d", len(cfg.ScanPaths))
	}
	if len(cfg.SecretPatterns) != 1 {
		t.Errorf("expected 1 secret pattern, got %d", len(cfg.SecretPatterns))
	}
	if len(cfg.IgnoreVars) != 2 {
		t.Errorf("expected 2 ignore vars, got %d", len(cfg.IgnoreVars))
	}
}

func TestLoadOrDefault(t *testing.T) {
	cfg := LoadOrDefault("/nonexistent/path")
	if cfg.EnvFile != ".env" {
		t.Error("should return default config for missing file")
	}
}
