package envfile

import (
	"testing"
)

func TestParseBasic(t *testing.T) {
	input := `KEY=value
DB_HOST=localhost
PORT=3000`
	vars, err := ParseString(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(vars) != 3 {
		t.Fatalf("expected 3 vars, got %d", len(vars))
	}
	if vars[0].Key != "KEY" || vars[0].Value != "value" {
		t.Errorf("unexpected: %+v", vars[0])
	}
	if vars[2].Value != "3000" {
		t.Errorf("unexpected port: %s", vars[2].Value)
	}
}

func TestParseQuoted(t *testing.T) {
	input := `KEY="value with spaces"
SINGLE='single quoted'`
	vars, err := ParseString(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(vars) != 2 {
		t.Fatalf("expected 2, got %d", len(vars))
	}
	if !vars[0].Quoted || vars[0].Value != "value with spaces" {
		t.Errorf("unexpected: %+v", vars[0])
	}
	if !vars[1].Quoted || vars[1].Value != "single quoted" {
		t.Errorf("unexpected: %+v", vars[1])
	}
}

func TestParseComments(t *testing.T) {
	input := `# This is a database URL
DATABASE_URL=postgres://localhost/db
KEY=value # inline comment`
	vars, err := ParseString(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(vars) != 2 {
		t.Fatalf("expected 2, got %d", len(vars))
	}
	if vars[0].Comment != "This is a database URL" {
		t.Errorf("unexpected comment: %q", vars[0].Comment)
	}
	if vars[1].Value != "value" {
		t.Errorf("inline comment not stripped: %q", vars[1].Value)
	}
}

func TestParseExport(t *testing.T) {
	input := `export KEY=value
export OTHER="quoted"`
	vars, err := ParseString(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(vars) != 2 {
		t.Fatalf("expected 2, got %d", len(vars))
	}
	if vars[0].Key != "KEY" || vars[0].Value != "value" {
		t.Errorf("unexpected: %+v", vars[0])
	}
}

func TestParseEmpty(t *testing.T) {
	input := `EMPTY=
NOVALUE`
	vars, err := ParseString(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(vars) != 2 {
		t.Fatalf("expected 2, got %d", len(vars))
	}
	if !vars[0].HasValue || vars[0].Value != "" {
		t.Errorf("EMPTY should have value: %+v", vars[0])
	}
	if vars[1].HasValue {
		t.Errorf("NOVALUE should not have value: %+v", vars[1])
	}
}

func TestParseMultilineEscape(t *testing.T) {
	input := `KEY="line1\nline2"`
	vars, err := ParseString(input)
	if err != nil {
		t.Fatal(err)
	}
	if vars[0].Value != "line1\nline2" {
		t.Errorf("expected newline in value, got: %q", vars[0].Value)
	}
}

func TestParseInterpolation(t *testing.T) {
	input := `BASE=/app
FULL=${BASE}/data`
	vars, err := ParseString(input)
	if err != nil {
		t.Fatal(err)
	}
	if vars[1].Value != "${BASE}/data" {
		t.Errorf("interpolation should be preserved: %q", vars[1].Value)
	}
}

func TestParseLineNumbers(t *testing.T) {
	input := `
KEY1=a

KEY2=b`
	vars, err := ParseString(input)
	if err != nil {
		t.Fatal(err)
	}
	if vars[0].Line != 2 || vars[1].Line != 4 {
		t.Errorf("unexpected lines: %d, %d", vars[0].Line, vars[1].Line)
	}
}
