// Package differ compares two sets of environment variables.
package differ

import (
	"fmt"
	"strings"

	"github.com/AbdullahTarakji/envguard/internal/envfile"
	"github.com/fatih/color"
)

// DiffType represents the type of difference.
type DiffType string

const (
	// DiffAdded means the variable exists only in the second file.
	DiffAdded DiffType = "added"
	// DiffRemoved means the variable exists only in the first file.
	DiffRemoved DiffType = "removed"
	// DiffChanged means the variable exists in both but with different values.
	DiffChanged DiffType = "changed"
	// DiffUnchanged means the variable is identical in both.
	DiffUnchanged DiffType = "unchanged"
)

// DiffEntry represents a single difference between two env files.
type DiffEntry struct {
	Key      string   `json:"key"`
	Type     DiffType `json:"type"`
	ValueA   string   `json:"value_a,omitempty"`
	ValueB   string   `json:"value_b,omitempty"`
	LineA    int      `json:"line_a,omitempty"`
	LineB    int      `json:"line_b,omitempty"`
}

// Diff compares two sets of env vars and returns the differences.
func Diff(a, b []envfile.EnvVar) []DiffEntry {
	aMap := make(map[string]envfile.EnvVar)
	bMap := make(map[string]envfile.EnvVar)
	for _, v := range a {
		aMap[v.Key] = v
	}
	for _, v := range b {
		bMap[v.Key] = v
	}

	var entries []DiffEntry

	// Check all keys in a
	for _, v := range a {
		bv, exists := bMap[v.Key]
		if !exists {
			entries = append(entries, DiffEntry{
				Key:    v.Key,
				Type:   DiffRemoved,
				ValueA: v.Value,
				LineA:  v.Line,
			})
		} else if v.Value != bv.Value {
			entries = append(entries, DiffEntry{
				Key:    v.Key,
				Type:   DiffChanged,
				ValueA: v.Value,
				ValueB: bv.Value,
				LineA:  v.Line,
				LineB:  bv.Line,
			})
		} else {
			entries = append(entries, DiffEntry{
				Key:    v.Key,
				Type:   DiffUnchanged,
				ValueA: v.Value,
				ValueB: bv.Value,
				LineA:  v.Line,
				LineB:  bv.Line,
			})
		}
	}

	// Check keys only in b
	for _, v := range b {
		if _, exists := aMap[v.Key]; !exists {
			entries = append(entries, DiffEntry{
				Key:    v.Key,
				Type:   DiffAdded,
				ValueB: v.Value,
				LineB:  v.Line,
			})
		}
	}

	return entries
}

// FormatDiff returns a colored string representation of the diff.
func FormatDiff(entries []DiffEntry, mask bool) string {
	var sb strings.Builder
	green := color.New(color.FgGreen).SprintFunc()
	red := color.New(color.FgRed).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()

	for _, e := range entries {
		va := e.ValueA
		vb := e.ValueB
		if mask {
			if va != "" {
				va = "*****"
			}
			if vb != "" {
				vb = "*****"
			}
		}

		switch e.Type {
		case DiffAdded:
			sb.WriteString(green(fmt.Sprintf("+ %s=%s (line %d)\n", e.Key, vb, e.LineB)))
		case DiffRemoved:
			sb.WriteString(red(fmt.Sprintf("- %s=%s (line %d)\n", e.Key, va, e.LineA)))
		case DiffChanged:
			sb.WriteString(yellow(fmt.Sprintf("~ %s: %s → %s (line %d → %d)\n", e.Key, va, vb, e.LineA, e.LineB)))
		case DiffUnchanged:
			sb.WriteString(fmt.Sprintf("  %s=%s\n", e.Key, va))
		}
	}

	return sb.String()
}
