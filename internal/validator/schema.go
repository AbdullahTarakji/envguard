package validator

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// SchemaEntry represents a single entry in the .env.schema file.
type SchemaEntry struct {
	Key         string
	Type        string
	Required    bool
	Default     string
	Constraints map[string]string
}

// Schema represents a parsed .env.schema file.
type Schema struct {
	Entries []SchemaEntry
}

// ParseSchema reads and parses a .env.schema file.
func ParseSchema(path string) (*Schema, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening schema file: %w", err)
	}
	defer f.Close()

	schema := &Schema{}
	scanner := bufio.NewScanner(f)
	var pendingMeta string

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			pendingMeta = ""
			continue
		}

		if strings.HasPrefix(line, "#") {
			pendingMeta = strings.TrimSpace(strings.TrimPrefix(line, "#"))
			continue
		}

		key := line
		if idx := strings.Index(line, "="); idx >= 0 {
			key = strings.TrimSpace(line[:idx])
		}

		entry := SchemaEntry{
			Key:         key,
			Type:        "string",
			Required:    true,
			Constraints: make(map[string]string),
		}

		if pendingMeta != "" {
			parseMetadata(pendingMeta, &entry)
		}

		schema.Entries = append(schema.Entries, entry)
		pendingMeta = ""
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading schema: %w", err)
	}

	return schema, nil
}

func parseMetadata(meta string, entry *SchemaEntry) {
	parts := strings.Split(meta, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)

		if strings.HasPrefix(part, "type:") {
			entry.Type = strings.TrimSpace(strings.TrimPrefix(part, "type:"))
			continue
		}
		if part == "required" {
			entry.Required = true
			continue
		}
		if part == "optional" {
			entry.Required = false
			continue
		}
		if strings.HasPrefix(part, "default:") {
			entry.Default = strings.TrimSpace(strings.TrimPrefix(part, "default:"))
			continue
		}
		if strings.HasPrefix(part, "min:") {
			entry.Constraints["min"] = strings.TrimSpace(strings.TrimPrefix(part, "min:"))
			continue
		}
		if strings.HasPrefix(part, "max:") {
			entry.Constraints["max"] = strings.TrimSpace(strings.TrimPrefix(part, "max:"))
			continue
		}
	}
}

// ParseSchemaString parses a schema from a string.
func ParseSchemaString(content string) (*Schema, error) {
	tmpFile, err := os.CreateTemp("", "schema-*.env")
	if err != nil {
		return nil, fmt.Errorf("creating temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := tmpFile.WriteString(content); err != nil {
		return nil, fmt.Errorf("writing temp file: %w", err)
	}
	tmpFile.Close()

	return ParseSchema(tmpFile.Name())
}
