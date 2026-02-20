package validator

import (
	"fmt"

	"github.com/AbdullahTarakji/envguard/internal/envfile"
	"github.com/AbdullahTarakji/envguard/internal/scanner"
)

// Severity represents the severity of a validation result.
type Severity string

const (
	// SeverityError indicates a required variable is missing or invalid.
	SeverityError Severity = "error"
	// SeverityWarning indicates a potential issue (e.g., unused variable).
	SeverityWarning Severity = "warning"
	// SeverityInfo indicates informational messages.
	SeverityInfo Severity = "info"
)

// Result represents a single validation finding.
type Result struct {
	Severity Severity `json:"severity"`
	Key      string   `json:"key"`
	Message  string   `json:"message"`
}

// ValidateAgainstSchema validates env vars against a schema.
func ValidateAgainstSchema(vars []envfile.EnvVar, schema *Schema) []Result {
	var results []Result
	envMap := make(map[string]envfile.EnvVar)
	for _, v := range vars {
		envMap[v.Key] = v
	}

	usedKeys := make(map[string]bool)

	for _, entry := range schema.Entries {
		usedKeys[entry.Key] = true
		ev, exists := envMap[entry.Key]

		if !exists || (!ev.HasValue && entry.Default == "") {
			if entry.Required {
				results = append(results, Result{
					Severity: SeverityError,
					Key:      entry.Key,
					Message:  fmt.Sprintf("required variable %q is missing", entry.Key),
				})
			} else {
				results = append(results, Result{
					Severity: SeverityInfo,
					Key:      entry.Key,
					Message:  fmt.Sprintf("optional variable %q is not set", entry.Key),
				})
			}
			continue
		}

		value := ev.Value
		if value == "" && entry.Default != "" {
			continue // default will be used
		}

		if value != "" {
			if err := ValidateType(value, entry.Type, entry.Constraints); err != nil {
				results = append(results, Result{
					Severity: SeverityError,
					Key:      entry.Key,
					Message:  fmt.Sprintf("variable %q: %v", entry.Key, err),
				})
			}
		}
	}

	// Check for vars not in schema
	for _, v := range vars {
		if !usedKeys[v.Key] {
			results = append(results, Result{
				Severity: SeverityWarning,
				Key:      v.Key,
				Message:  fmt.Sprintf("variable %q is defined but not in schema", v.Key),
			})
		}
	}

	return results
}

// ValidateAgainstCode validates env vars against code references.
func ValidateAgainstCode(vars []envfile.EnvVar, refs []scanner.EnvReference) []Result {
	var results []Result
	envMap := make(map[string]bool)
	for _, v := range vars {
		envMap[v.Key] = true
	}

	codeVars := make(map[string]bool)
	for _, r := range refs {
		codeVars[r.VarName] = true
	}

	// Vars used in code but missing from .env
	for name := range codeVars {
		if !envMap[name] {
			results = append(results, Result{
				Severity: SeverityError,
				Key:      name,
				Message:  fmt.Sprintf("variable %q is used in code but missing from .env", name),
			})
		}
	}

	// Vars in .env but not used in code
	for _, v := range vars {
		if !codeVars[v.Key] {
			results = append(results, Result{
				Severity: SeverityWarning,
				Key:      v.Key,
				Message:  fmt.Sprintf("variable %q is defined in .env but not used in code", v.Key),
			})
		}
	}

	return results
}

// HasErrors returns true if any result is an error.
func HasErrors(results []Result) bool {
	for _, r := range results {
		if r.Severity == SeverityError {
			return true
		}
	}
	return false
}

// HasWarnings returns true if any result is a warning.
func HasWarnings(results []Result) bool {
	for _, r := range results {
		if r.Severity == SeverityWarning {
			return true
		}
	}
	return false
}
