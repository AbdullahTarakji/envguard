package gitguard

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Finding represents a security finding.
type Finding struct {
	Type     string `json:"type"`
	File     string `json:"file,omitempty"`
	Line     int    `json:"line,omitempty"`
	Pattern  string `json:"pattern,omitempty"`
	Message  string `json:"message"`
	Severity string `json:"severity"`
}

// CheckGitignore checks if the given env file is listed in .gitignore.
func CheckGitignore(rootPath, envFile string) *Finding {
	gitignorePath := filepath.Join(rootPath, ".gitignore")
	f, err := os.Open(gitignorePath)
	if err != nil {
		return &Finding{
			Type:     "gitignore_missing",
			Message:  ".gitignore file not found",
			Severity: "warning",
		}
	}
	defer f.Close()

	envBase := filepath.Base(envFile)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == envFile || line == envBase || line == ".env" || line == ".env*" {
			return nil // it's ignored, good
		}
	}

	return &Finding{
		Type:     "gitignore_missing_env",
		File:     envFile,
		Message:  fmt.Sprintf("%s is not in .gitignore — secrets may be committed", envFile),
		Severity: "error",
	}
}

// ScanForSecrets scans a file for common secret patterns.
func ScanForSecrets(filePath string, patterns []SecretPattern) ([]Finding, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("opening file for secret scan: %w", err)
	}
	defer f.Close()

	var findings []Finding
	scanner := bufio.NewScanner(f)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		for _, p := range patterns {
			if p.Pattern.MatchString(line) {
				findings = append(findings, Finding{
					Type:     "secret_detected",
					File:     filePath,
					Line:     lineNum,
					Pattern:  p.Name,
					Message:  fmt.Sprintf("potential %s found at line %d", p.Name, lineNum),
					Severity: "error",
				})
			}
		}
	}

	return findings, nil
}

// GeneratePreCommitHook returns the content of a pre-commit hook script.
func GeneratePreCommitHook() string {
	return `#!/bin/sh
# envguard pre-commit hook
# Runs envguard check before each commit

if command -v envguard >/dev/null 2>&1; then
    envguard check
    exit $?
else
    echo "Warning: envguard is not installed. Skipping env checks."
    exit 0
fi
`
}

// InstallHook installs the pre-commit hook in the given git repository.
func InstallHook(repoPath string) error {
	hookDir := filepath.Join(repoPath, ".git", "hooks")
	if _, err := os.Stat(filepath.Join(repoPath, ".git")); os.IsNotExist(err) {
		return fmt.Errorf("not a git repository: %s", repoPath)
	}

	if err := os.MkdirAll(hookDir, 0755); err != nil {
		return fmt.Errorf("creating hooks directory: %w", err)
	}

	hookPath := filepath.Join(hookDir, "pre-commit")
	if err := os.WriteFile(hookPath, []byte(GeneratePreCommitHook()), 0755); err != nil {
		return fmt.Errorf("writing pre-commit hook: %w", err)
	}

	return nil
}
