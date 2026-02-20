package validator

import (
	"testing"

	"github.com/AbdullahTarakji/envguard/internal/envfile"
	"github.com/AbdullahTarakji/envguard/internal/scanner"
)

func TestValidateType(t *testing.T) {
	tests := []struct {
		value       string
		typ         string
		constraints map[string]string
		wantErr     bool
	}{
		{"hello", "string", nil, false},
		{"", "string", nil, true},
		{"42", "int", nil, false},
		{"abc", "int", nil, true},
		{"5", "int", map[string]string{"min": "1", "max": "10"}, false},
		{"15", "int", map[string]string{"min": "1", "max": "10"}, true},
		{"true", "bool", nil, false},
		{"yes", "bool", nil, false},
		{"maybe", "bool", nil, true},
		{"https://example.com", "url", nil, false},
		{"not-a-url", "url", nil, true},
		{"user@example.com", "email", nil, false},
		{"not-email", "email", nil, true},
		{"8080", "port", nil, false},
		{"0", "port", nil, true},
		{"70000", "port", nil, true},
		{"dev", "enum(dev,prod)", nil, false},
		{"staging", "enum(dev,prod)", nil, true},
	}
	for _, tt := range tests {
		err := ValidateType(tt.value, tt.typ, tt.constraints)
		if (err != nil) != tt.wantErr {
			t.Errorf("ValidateType(%q, %q) err=%v, wantErr=%v", tt.value, tt.typ, err, tt.wantErr)
		}
	}
}

func TestParseSchema(t *testing.T) {
	content := `# type: string, required
DATABASE_URL=
# type: int, required, min: 1, max: 65535
PORT=
# type: bool, optional, default: false
DEBUG=`
	schema, err := ParseSchemaString(content)
	if err != nil {
		t.Fatal(err)
	}
	if len(schema.Entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(schema.Entries))
	}
	if schema.Entries[0].Key != "DATABASE_URL" || schema.Entries[0].Type != "string" {
		t.Errorf("unexpected: %+v", schema.Entries[0])
	}
	if schema.Entries[1].Constraints["min"] != "1" {
		t.Errorf("missing min constraint: %+v", schema.Entries[1])
	}
	if schema.Entries[2].Required {
		t.Errorf("DEBUG should be optional")
	}
}

func TestValidateAgainstSchema(t *testing.T) {
	schema := &Schema{
		Entries: []SchemaEntry{
			{Key: "PORT", Type: "int", Required: true, Constraints: map[string]string{"min": "1", "max": "65535"}},
			{Key: "DEBUG", Type: "bool", Required: false, Default: "false", Constraints: map[string]string{}},
			{Key: "URL", Type: "url", Required: true, Constraints: map[string]string{}},
		},
	}
	vars := []envfile.EnvVar{
		{Key: "PORT", Value: "3000", HasValue: true},
		{Key: "EXTRA", Value: "val", HasValue: true},
	}
	results := ValidateAgainstSchema(vars, schema)

	hasURLError := false
	hasExtraWarning := false
	for _, r := range results {
		if r.Key == "URL" && r.Severity == SeverityError {
			hasURLError = true
		}
		if r.Key == "EXTRA" && r.Severity == SeverityWarning {
			hasExtraWarning = true
		}
	}
	if !hasURLError {
		t.Error("expected error for missing URL")
	}
	if !hasExtraWarning {
		t.Error("expected warning for EXTRA")
	}
}

func TestValidateAgainstCode(t *testing.T) {
	vars := []envfile.EnvVar{
		{Key: "PORT", Value: "3000", HasValue: true},
		{Key: "UNUSED", Value: "val", HasValue: true},
	}
	refs := []scanner.EnvReference{
		{VarName: "PORT"},
		{VarName: "MISSING"},
	}
	results := ValidateAgainstCode(vars, refs)

	hasMissing := false
	hasUnused := false
	for _, r := range results {
		if r.Key == "MISSING" && r.Severity == SeverityError {
			hasMissing = true
		}
		if r.Key == "UNUSED" && r.Severity == SeverityWarning {
			hasUnused = true
		}
	}
	if !hasMissing {
		t.Error("expected error for MISSING")
	}
	if !hasUnused {
		t.Error("expected warning for UNUSED")
	}
}
