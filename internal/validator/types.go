// Package validator provides .env file validation against schemas and code usage.
package validator

import (
	"fmt"
	"strconv"
	"strings"
)

// ValidateType checks if a value conforms to the given type.
func ValidateType(value string, typ string, constraints map[string]string) error {
	switch {
	case typ == "string":
		return validateString(value)
	case typ == "int":
		return validateInt(value, constraints)
	case typ == "bool":
		return validateBool(value)
	case typ == "url":
		return validateURL(value)
	case typ == "email":
		return validateEmail(value)
	case typ == "port":
		return validatePort(value)
	case strings.HasPrefix(typ, "enum("):
		return validateEnum(value, typ)
	default:
		return nil // unknown type, skip
	}
}

func validateString(value string) error {
	if value == "" {
		return fmt.Errorf("string value cannot be empty")
	}
	return nil
}

func validateInt(value string, constraints map[string]string) error {
	n, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("not a valid integer: %q", value)
	}
	if minStr, ok := constraints["min"]; ok {
		min, _ := strconv.Atoi(minStr)
		if n < min {
			return fmt.Errorf("value %d is less than minimum %d", n, min)
		}
	}
	if maxStr, ok := constraints["max"]; ok {
		max, _ := strconv.Atoi(maxStr)
		if n > max {
			return fmt.Errorf("value %d is greater than maximum %d", n, max)
		}
	}
	return nil
}

func validateBool(value string) error {
	lower := strings.ToLower(value)
	switch lower {
	case "true", "false", "1", "0", "yes", "no":
		return nil
	default:
		return fmt.Errorf("not a valid bool: %q (expected true/false/1/0/yes/no)", value)
	}
}

func validateURL(value string) error {
	if !strings.HasPrefix(value, "http://") && !strings.HasPrefix(value, "https://") {
		return fmt.Errorf("not a valid URL: %q (must start with http:// or https://)", value)
	}
	return nil
}

func validateEmail(value string) error {
	if !strings.Contains(value, "@") || !strings.Contains(value, ".") {
		return fmt.Errorf("not a valid email: %q", value)
	}
	return nil
}

func validatePort(value string) error {
	n, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("not a valid port: %q", value)
	}
	if n < 1 || n > 65535 {
		return fmt.Errorf("port %d out of range (1-65535)", n)
	}
	return nil
}

func validateEnum(value string, typ string) error {
	// enum(val1,val2,val3)
	inner := strings.TrimPrefix(typ, "enum(")
	inner = strings.TrimSuffix(inner, ")")
	options := strings.Split(inner, ",")
	for _, opt := range options {
		if strings.TrimSpace(opt) == value {
			return nil
		}
	}
	return fmt.Errorf("value %q not in allowed values: %s", value, inner)
}
