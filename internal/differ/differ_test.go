package differ

import (
	"testing"

	"github.com/AbdullahTarakji/envguard/internal/envfile"
)

func TestDiff(t *testing.T) {
	a := []envfile.EnvVar{
		{Key: "PORT", Value: "3000", Line: 1, HasValue: true},
		{Key: "HOST", Value: "localhost", Line: 2, HasValue: true},
		{Key: "REMOVED", Value: "val", Line: 3, HasValue: true},
	}
	b := []envfile.EnvVar{
		{Key: "PORT", Value: "8080", Line: 1, HasValue: true},
		{Key: "HOST", Value: "localhost", Line: 2, HasValue: true},
		{Key: "ADDED", Value: "new", Line: 3, HasValue: true},
	}

	entries := Diff(a, b)

	counts := map[DiffType]int{}
	for _, e := range entries {
		counts[e.Type]++
	}

	if counts[DiffChanged] != 1 {
		t.Errorf("expected 1 changed, got %d", counts[DiffChanged])
	}
	if counts[DiffUnchanged] != 1 {
		t.Errorf("expected 1 unchanged, got %d", counts[DiffUnchanged])
	}
	if counts[DiffRemoved] != 1 {
		t.Errorf("expected 1 removed, got %d", counts[DiffRemoved])
	}
	if counts[DiffAdded] != 1 {
		t.Errorf("expected 1 added, got %d", counts[DiffAdded])
	}
}

func TestFormatDiffMask(t *testing.T) {
	entries := []DiffEntry{
		{Key: "SECRET", Type: DiffChanged, ValueA: "password123", ValueB: "newpass", LineA: 1, LineB: 1},
	}
	out := FormatDiff(entries, true)
	if contains(out, "password123") || contains(out, "newpass") {
		t.Error("mask should hide values")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
