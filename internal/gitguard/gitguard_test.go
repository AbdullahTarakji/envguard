package gitguard

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckGitignore(t *testing.T) {
	dir := t.TempDir()

	// No .gitignore
	f := CheckGitignore(dir, ".env")
	if f == nil || f.Type != "gitignore_missing" {
		t.Error("expected gitignore_missing finding")
	}

	// .gitignore without .env
	_ = os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("node_modules/\n"), 0644)
	f = CheckGitignore(dir, ".env")
	if f == nil || f.Type != "gitignore_missing_env" {
		t.Error("expected gitignore_missing_env finding")
	}

	// .gitignore with .env
	_ = os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".env\nnode_modules/\n"), 0644)
	f = CheckGitignore(dir, ".env")
	if f != nil {
		t.Errorf("expected no finding, got: %+v", f)
	}
}

func TestScanForSecrets(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.txt")
	content := `DB_URL=postgres://localhost/db
AWS_KEY=AKIAIOSFODNN7EXAMPLE1
-----BEGIN RSA PRIVATE KEY-----
normal_line=hello`
	_ = os.WriteFile(file, []byte(content), 0644)

	findings, err := ScanForSecrets(file, DefaultPatterns())
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) < 2 {
		t.Errorf("expected at least 2 findings, got %d", len(findings))
	}
}

func TestInstallHook(t *testing.T) {
	dir := t.TempDir()

	// Not a git repo
	err := InstallHook(dir)
	if err == nil {
		t.Error("expected error for non-git repo")
	}

	// Create .git dir
	_ = os.MkdirAll(filepath.Join(dir, ".git"), 0755)
	err = InstallHook(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hookPath := filepath.Join(dir, ".git", "hooks", "pre-commit")
	if _, err := os.Stat(hookPath); os.IsNotExist(err) {
		t.Error("hook file not created")
	}
}

func TestDefaultPatterns(t *testing.T) {
	patterns := DefaultPatterns()
	if len(patterns) == 0 {
		t.Error("expected default patterns")
	}

	// Test AWS pattern
	awsKey := "AKIAIOSFODNN7EXAMPLE1"
	matched := false
	for _, p := range patterns {
		if p.Pattern.MatchString(awsKey) {
			matched = true
			break
		}
	}
	if !matched {
		t.Error("AWS key pattern should match")
	}
}
