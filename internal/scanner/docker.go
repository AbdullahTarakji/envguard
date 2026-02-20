package scanner

import "regexp"

// DockerScanner scans Dockerfiles and docker-compose files for env var usage.
type DockerScanner struct{}

var dockerPatterns = []*regexp.Regexp{
	regexp.MustCompile(`^ENV\s+([A-Z_][A-Z0-9_]*)[=\s]`),
	regexp.MustCompile(`^ARG\s+([A-Z_][A-Z0-9_]*)`),
	regexp.MustCompile(`\$\{([A-Z_][A-Z0-9_]*)\}`),
}

// Extensions returns Docker-related file extensions.
func (d *DockerScanner) Extensions() []string {
	return []string{".dockerfile", ".yml", ".yaml"}
}

// ScanLine scans a line for Docker env var references.
func (d *DockerScanner) ScanLine(line string) []string {
	var vars []string
	for _, p := range dockerPatterns {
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
func (d *DockerScanner) Language() string {
	return "docker"
}
