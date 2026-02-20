// Package gitguard provides security checks for environment files and git repositories.
package gitguard

import "regexp"

// SecretPattern represents a pattern for detecting secrets.
type SecretPattern struct {
	Name    string
	Pattern *regexp.Regexp
}

// DefaultPatterns returns the built-in secret detection patterns.
func DefaultPatterns() []SecretPattern {
	return []SecretPattern{
		{
			Name:    "AWS Access Key",
			Pattern: regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
		},
		{
			Name:    "Private Key",
			Pattern: regexp.MustCompile(`-----BEGIN\s+(?:RSA\s+|EC\s+)?PRIVATE\s+KEY-----`),
		},
		{
			Name:    "JWT Token",
			Pattern: regexp.MustCompile(`eyJ[A-Za-z0-9\-_]+\.eyJ[A-Za-z0-9\-_]+\.[A-Za-z0-9\-_.+/=]+`),
		},
		{
			Name:    "Generic Secret",
			Pattern: regexp.MustCompile(`(?i)(?:key|secret|token|password|passwd|pwd)\s*[=:]\s*['"]?[A-Za-z0-9/+=]{20,}['"]?`),
		},
	}
}
