// Package envfile provides parsing for .env files.
package envfile

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// EnvVar represents a single environment variable parsed from a .env file.
type EnvVar struct {
	Key      string
	Value    string
	Line     int
	HasValue bool
	Comment  string
	Quoted   bool
}

// Parse reads and parses a .env file, returning the list of environment variables.
func Parse(path string) ([]EnvVar, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening env file: %w", err)
	}
	defer f.Close()

	return ParseReader(bufio.NewScanner(f))
}

// ParseReader parses env vars from a scanner.
func ParseReader(scanner *bufio.Scanner) ([]EnvVar, error) {
	var vars []EnvVar
	lineNum := 0
	var pendingComment string

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		// Skip empty lines
		if trimmed == "" {
			pendingComment = ""
			continue
		}

		// Comment line
		if strings.HasPrefix(trimmed, "#") {
			pendingComment = strings.TrimSpace(strings.TrimPrefix(trimmed, "#"))
			continue
		}

		// Strip "export " prefix
		if strings.HasPrefix(trimmed, "export ") {
			trimmed = strings.TrimSpace(strings.TrimPrefix(trimmed, "export "))
		}

		ev, err := parseLine(trimmed, lineNum, pendingComment)
		if err != nil {
			pendingComment = ""
			continue // skip malformed lines
		}
		vars = append(vars, ev)
		pendingComment = ""
	}

	if err := scanner.Err(); err != nil {
		return vars, fmt.Errorf("reading env file: %w", err)
	}

	return vars, nil
}

func parseLine(line string, lineNum int, comment string) (EnvVar, error) {
	ev := EnvVar{Line: lineNum, Comment: comment}

	eqIdx := strings.Index(line, "=")
	if eqIdx < 0 {
		// KEY without value
		ev.Key = strings.TrimSpace(line)
		if ev.Key == "" {
			return ev, fmt.Errorf("empty key")
		}
		ev.HasValue = false
		return ev, nil
	}

	ev.Key = strings.TrimSpace(line[:eqIdx])
	if ev.Key == "" {
		return ev, fmt.Errorf("empty key")
	}
	ev.HasValue = true
	rawValue := line[eqIdx+1:]

	// Check for quoted values
	trimVal := strings.TrimSpace(rawValue)
	if len(trimVal) >= 2 && (trimVal[0] == '"' && trimVal[len(trimVal)-1] == '"') {
		ev.Quoted = true
		ev.Value = trimVal[1 : len(trimVal)-1]
		// Handle escape sequences in double quotes
		ev.Value = strings.ReplaceAll(ev.Value, `\n`, "\n")
		ev.Value = strings.ReplaceAll(ev.Value, `\t`, "\t")
		ev.Value = strings.ReplaceAll(ev.Value, `\"`, `"`)
		return ev, nil
	}
	if len(trimVal) >= 2 && (trimVal[0] == '\'' && trimVal[len(trimVal)-1] == '\'') {
		ev.Quoted = true
		ev.Value = trimVal[1 : len(trimVal)-1]
		return ev, nil
	}

	// Unquoted: strip inline comment
	val := rawValue
	if idx := strings.Index(val, " #"); idx >= 0 {
		val = val[:idx]
	}
	ev.Value = strings.TrimSpace(val)
	return ev, nil
}

// ParseString parses env vars from a string.
func ParseString(content string) ([]EnvVar, error) {
	scanner := bufio.NewScanner(strings.NewReader(content))
	return ParseReader(scanner)
}
