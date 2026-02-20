// Package scanner scans source code for environment variable references.
package scanner

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// EnvReference represents an environment variable reference found in source code.
type EnvReference struct {
	VarName  string
	FilePath string
	Line     int
	Language string
}

// LanguageScanner defines the interface for language-specific scanners.
type LanguageScanner interface {
	// Extensions returns file extensions this scanner handles (e.g., ".js", ".ts").
	Extensions() []string
	// ScanLine scans a single line for env var references.
	ScanLine(line string) []string
	// Language returns the language name.
	Language() string
}

// Scanner orchestrates scanning across multiple languages.
type Scanner struct {
	scanners       []LanguageScanner
	ignorePatterns []string
}

// New creates a new Scanner with all built-in language scanners.
func New(ignorePatterns []string) *Scanner {
	return &Scanner{
		scanners: []LanguageScanner{
			&JavaScriptScanner{},
			&PythonScanner{},
			&GoScanner{},
			&RustScanner{},
			&DockerScanner{},
		},
		ignorePatterns: append(ignorePatterns, ".git/", "node_modules/", "vendor/", ".env"),
	}
}

// NewWithLanguages creates a scanner filtered to specific languages.
func NewWithLanguages(ignorePatterns []string, languages []string) *Scanner {
	s := New(ignorePatterns)
	if len(languages) == 0 {
		return s
	}
	langMap := make(map[string]bool)
	for _, l := range languages {
		langMap[strings.ToLower(l)] = true
	}
	var filtered []LanguageScanner
	for _, ls := range s.scanners {
		if langMap[strings.ToLower(ls.Language())] {
			filtered = append(filtered, ls)
		}
	}
	s.scanners = filtered
	return s
}

// Scan walks the directory tree and finds all env var references.
func (s *Scanner) Scan(root string) ([]EnvReference, error) {
	extMap := make(map[string]LanguageScanner)
	for _, ls := range s.scanners {
		for _, ext := range ls.Extensions() {
			extMap[ext] = ls
		}
	}

	var refs []EnvReference

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip errors
		}

		relPath, _ := filepath.Rel(root, path)
		if relPath == "" {
			relPath = "."
		}

		if info.IsDir() {
			if s.isIgnored(relPath + "/") {
				return filepath.SkipDir
			}
			return nil
		}

		if s.isIgnored(relPath) {
			return nil
		}

		ext := filepath.Ext(path)
		base := filepath.Base(path)

		// Check for Dockerfile/docker-compose by name
		ls, ok := extMap[ext]
		if !ok {
			if strings.HasPrefix(base, "Dockerfile") || strings.Contains(base, "docker-compose") {
				ls = &DockerScanner{}
			} else {
				return nil
			}
		}

		fileRefs, err := scanFile(path, relPath, ls)
		if err != nil {
			return nil // skip unreadable files
		}
		refs = append(refs, fileRefs...)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("scanning directory: %w", err)
	}

	return refs, nil
}

func (s *Scanner) isIgnored(path string) bool {
	for _, pattern := range s.ignorePatterns {
		if strings.Contains(path, pattern) {
			return true
		}
		matched, _ := filepath.Match(pattern, filepath.Base(path))
		if matched {
			return true
		}
	}
	return false
}

func scanFile(absPath, relPath string, ls LanguageScanner) ([]EnvReference, error) {
	f, err := os.Open(absPath)
	if err != nil {
		return nil, fmt.Errorf("opening file: %w", err)
	}
	defer f.Close()

	var refs []EnvReference
	scanner := bufio.NewScanner(f)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		varNames := ls.ScanLine(line)
		for _, name := range varNames {
			refs = append(refs, EnvReference{
				VarName:  name,
				FilePath: relPath,
				Line:     lineNum,
				Language: ls.Language(),
			})
		}
	}
	return refs, nil
}

// DeduplicateByName returns unique var names while keeping all references.
func DeduplicateByName(refs []EnvReference) []string {
	seen := make(map[string]bool)
	var names []string
	for _, r := range refs {
		if !seen[r.VarName] {
			seen[r.VarName] = true
			names = append(names, r.VarName)
		}
	}
	return names
}
