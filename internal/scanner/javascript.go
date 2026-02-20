package scanner

import "regexp"

// JavaScriptScanner scans JavaScript and TypeScript files for env var usage.
type JavaScriptScanner struct{}

var jsPatterns = []*regexp.Regexp{
	regexp.MustCompile(`process\.env\.([A-Z_][A-Z0-9_]*)`),
	regexp.MustCompile(`process\.env\[['"]([A-Z_][A-Z0-9_]*)['"]\]`),
	regexp.MustCompile(`import\.meta\.env\.([A-Z_][A-Z0-9_]*)`),
}

// Extensions returns JS/TS file extensions.
func (j *JavaScriptScanner) Extensions() []string {
	return []string{".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs"}
}

// ScanLine scans a line for JS/TS env var references.
func (j *JavaScriptScanner) ScanLine(line string) []string {
	var vars []string
	for _, p := range jsPatterns {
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
func (j *JavaScriptScanner) Language() string {
	return "js"
}
