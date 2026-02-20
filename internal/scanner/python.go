package scanner

import "regexp"

// PythonScanner scans Python files for env var usage.
type PythonScanner struct{}

var pyPatterns = []*regexp.Regexp{
	regexp.MustCompile(`os\.environ\[['"]([A-Z_][A-Z0-9_]*)['"]\]`),
	regexp.MustCompile(`os\.environ\.get\(['"]([A-Z_][A-Z0-9_]*)['"]\)?`),
	regexp.MustCompile(`os\.getenv\(['"]([A-Z_][A-Z0-9_]*)['"]\)?`),
}

// Extensions returns Python file extensions.
func (p *PythonScanner) Extensions() []string {
	return []string{".py"}
}

// ScanLine scans a line for Python env var references.
func (p *PythonScanner) ScanLine(line string) []string {
	var vars []string
	for _, pat := range pyPatterns {
		matches := pat.FindAllStringSubmatch(line, -1)
		for _, m := range matches {
			if len(m) > 1 {
				vars = append(vars, m[1])
			}
		}
	}
	return vars
}

// Language returns the language name.
func (p *PythonScanner) Language() string {
	return "py"
}
