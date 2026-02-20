package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestJavaScriptScanner(t *testing.T) {
	s := &JavaScriptScanner{}
	tests := []struct {
		line string
		want []string
	}{
		{`const url = process.env.DATABASE_URL`, []string{"DATABASE_URL"}},
		{`process.env['API_KEY']`, []string{"API_KEY"}},
		{`process.env["SECRET"]`, []string{"SECRET"}},
		{`const v = import.meta.env.VITE_APP_URL`, []string{"VITE_APP_URL"}},
		{`console.log("hello")`, nil},
	}
	for _, tt := range tests {
		got := s.ScanLine(tt.line)
		if len(got) != len(tt.want) {
			t.Errorf("ScanLine(%q) = %v, want %v", tt.line, got, tt.want)
		}
	}
}

func TestPythonScanner(t *testing.T) {
	s := &PythonScanner{}
	tests := []struct {
		line string
		want []string
	}{
		{`os.environ['DATABASE_URL']`, []string{"DATABASE_URL"}},
		{`os.environ.get('API_KEY')`, []string{"API_KEY"}},
		{`os.getenv('SECRET')`, []string{"SECRET"}},
		{`os.environ.get("PORT")`, []string{"PORT"}},
		{`print("hello")`, nil},
	}
	for _, tt := range tests {
		got := s.ScanLine(tt.line)
		if len(got) != len(tt.want) {
			t.Errorf("ScanLine(%q) = %v, want %v", tt.line, got, tt.want)
		}
	}
}

func TestGoScanner(t *testing.T) {
	s := &GoScanner{}
	tests := []struct {
		line string
		want []string
	}{
		{`v := os.Getenv("PORT")`, []string{"PORT"}},
		{`v, ok := os.LookupEnv("HOST")`, []string{"HOST"}},
		{`fmt.Println("hello")`, nil},
	}
	for _, tt := range tests {
		got := s.ScanLine(tt.line)
		if len(got) != len(tt.want) {
			t.Errorf("ScanLine(%q) = %v, want %v", tt.line, got, tt.want)
		}
	}
}

func TestRustScanner(t *testing.T) {
	s := &RustScanner{}
	tests := []struct {
		line string
		want []string
	}{
		{`let v = std::env::var("DATABASE_URL")`, []string{"DATABASE_URL"}},
		{`let v = env::var("PORT")`, []string{"PORT"}},
		{`let v = env!("SECRET")`, []string{"SECRET"}},
		{`println!("hello")`, nil},
	}
	for _, tt := range tests {
		got := s.ScanLine(tt.line)
		if len(got) != len(tt.want) {
			t.Errorf("ScanLine(%q) = %v, want %v", tt.line, got, tt.want)
		}
	}
}

func TestDockerScanner(t *testing.T) {
	s := &DockerScanner{}
	tests := []struct {
		line string
		want []string
	}{
		{`ENV PORT=3000`, []string{"PORT"}},
		{`ARG NODE_ENV`, []string{"NODE_ENV"}},
		{`RUN echo ${DATABASE_URL}`, []string{"DATABASE_URL"}},
		{`RUN echo hello`, nil},
	}
	for _, tt := range tests {
		got := s.ScanLine(tt.line)
		if len(got) != len(tt.want) {
			t.Errorf("ScanLine(%q) = %v, want %v", tt.line, got, tt.want)
		}
	}
}

func TestScanDirectory(t *testing.T) {
	dir := t.TempDir()
	// Create a JS file
	jsContent := `const db = process.env.DATABASE_URL;
const port = process.env.PORT;`
	_ = os.WriteFile(filepath.Join(dir, "app.js"), []byte(jsContent), 0644)

	// Create a Python file
	pyContent := `url = os.getenv('API_KEY')`
	_ = os.WriteFile(filepath.Join(dir, "app.py"), []byte(pyContent), 0644)

	s := New(nil)
	refs, err := s.Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 3 {
		t.Errorf("expected 3 refs, got %d", len(refs))
	}

	names := DeduplicateByName(refs)
	if len(names) != 3 {
		t.Errorf("expected 3 unique names, got %d", len(names))
	}
}
