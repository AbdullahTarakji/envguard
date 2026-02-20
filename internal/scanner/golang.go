package scanner

import "regexp"

// GoScanner scans Go files for env var usage.
type GoScanner struct{}

var goPatterns = []*regexp.Regexp{
	regexp.MustCompile(`os\.Getenv\("([A-Z_][A-Z0-9_]*)"\)`),
	regexp.MustCompile(`os\.LookupEnv\("([A-Z_][A-Z0-9_]*)"\)`),
}

// Extensions returns Go file extensions.
func (g *GoScanner) Extensions() []string {
	return []string{".go"}
}

// ScanLine scans a line for Go env var references.
func (g *GoScanner) ScanLine(line string) []string {
	var vars []string
	for _, p := range goPatterns {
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
func (g *GoScanner) Language() string {
	return "go"
}
