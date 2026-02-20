package scanner

import "regexp"

// RustScanner scans Rust files for env var usage.
type RustScanner struct{}

var rustPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?:std::)?env::var\("([A-Z_][A-Z0-9_]*)"\)`),
	regexp.MustCompile(`env!\("([A-Z_][A-Z0-9_]*)"\)`),
}

// Extensions returns Rust file extensions.
func (r *RustScanner) Extensions() []string {
	return []string{".rs"}
}

// ScanLine scans a line for Rust env var references.
func (r *RustScanner) ScanLine(line string) []string {
	var vars []string
	for _, p := range rustPatterns {
		matches := p.FindAllStringSubmatch(line, -1)
		for _, m := range matches {
			if len(m) > 1 {
				vars = append(vars, m[1])
			}
		}
	}
	return vars
}

// Language returns the language name.
func (r *RustScanner) Language() string {
	return "rs"
}
