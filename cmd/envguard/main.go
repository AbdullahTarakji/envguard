// Package main is the entry point for the envguard CLI.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/AbdullahTarakji/envguard/internal/config"
	"github.com/AbdullahTarakji/envguard/internal/differ"
	"github.com/AbdullahTarakji/envguard/internal/envfile"
	"github.com/AbdullahTarakji/envguard/internal/gitguard"
	"github.com/AbdullahTarakji/envguard/internal/scanner"
	envsync "github.com/AbdullahTarakji/envguard/internal/sync"
	"github.com/AbdullahTarakji/envguard/internal/validator"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var version = "0.1.0"

func main() {
	rootCmd := &cobra.Command{
		Use:   "envguard",
		Short: "Smart .env file manager for developers",
		Long:  "envguard helps you manage, validate, and secure your .env files.",
	}

	rootCmd.AddCommand(
		scanCmd(),
		validateCmd(),
		diffCmd(),
		initCmd(),
		checkCmd(),
		encryptCmd(),
		decryptCmd(),
		hookCmd(),
		versionCmd(),
	)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func scanCmd() *cobra.Command {
	var jsonOutput bool
	var lang string

	cmd := &cobra.Command{
		Use:   "scan [path]",
		Short: "Scan source code for environment variable usage",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "."
			if len(args) > 0 {
				path = args[0]
			}

			cfg := config.LoadOrDefault(filepath.Join(path, ".envguard.yaml"))
			var languages []string
			if lang != "" {
				languages = strings.Split(lang, ",")
			}

			s := scanner.NewWithLanguages(cfg.IgnorePatterns, languages)
			refs, err := s.Scan(path)
			if err != nil {
				return fmt.Errorf("scanning: %w", err)
			}

			if jsonOutput {
				return json.NewEncoder(os.Stdout).Encode(refs)
			}

			names := scanner.DeduplicateByName(refs)
			fmt.Printf("Found %d unique environment variables in %d references:\n\n", len(names), len(refs))
			for _, r := range refs {
				fmt.Printf("  %-30s %s:%d (%s)\n", r.VarName, r.FilePath, r.Line, r.Language)
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	cmd.Flags().StringVar(&lang, "lang", "", "Filter by language (js,py,go,rs,docker)")
	return cmd
}

func validateCmd() *cobra.Command {
	var schemaPath, envPath string
	var codeOnly, strict, jsonOutput bool

	cmd := &cobra.Command{
		Use:   "validate [path]",
		Short: "Validate .env file against schema or code",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "."
			if len(args) > 0 {
				path = args[0]
			}

			cfg := config.LoadOrDefault(filepath.Join(path, ".envguard.yaml"))
			if envPath == "" {
				envPath = filepath.Join(path, cfg.EnvFile)
			}
			if schemaPath == "" {
				schemaPath = filepath.Join(path, cfg.SchemaFile)
			}

			vars, err := envfile.Parse(envPath)
			if err != nil {
				return fmt.Errorf("parsing env file: %w", err)
			}

			var results []validator.Result

			if !codeOnly {
				if _, err := os.Stat(schemaPath); err == nil {
					schema, err := validator.ParseSchema(schemaPath)
					if err != nil {
						return fmt.Errorf("parsing schema: %w", err)
					}
					results = append(results, validator.ValidateAgainstSchema(vars, schema)...)
				}
			}

			if codeOnly || schemaPath == "" {
				s := scanner.New(cfg.IgnorePatterns)
				refs, err := s.Scan(path)
				if err != nil {
					return fmt.Errorf("scanning code: %w", err)
				}
				results = append(results, validator.ValidateAgainstCode(vars, refs)...)
			}

			if jsonOutput {
				return json.NewEncoder(os.Stdout).Encode(results)
			}

			printResults(results)

			if validator.HasErrors(results) {
				return fmt.Errorf("validation failed with errors")
			}
			if strict && validator.HasWarnings(results) {
				return fmt.Errorf("validation failed with warnings (strict mode)")
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&schemaPath, "schema", "", "Schema file path")
	cmd.Flags().StringVar(&envPath, "env", "", "Env file path (default .env)")
	cmd.Flags().BoolVar(&codeOnly, "code", false, "Validate against code usage only")
	cmd.Flags().BoolVar(&strict, "strict", false, "Treat warnings as errors")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	return cmd
}

func diffCmd() *cobra.Command {
	var mask, jsonOutput bool

	cmd := &cobra.Command{
		Use:   "diff <file1> <file2>",
		Short: "Diff two .env files",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := envfile.Parse(args[0])
			if err != nil {
				return fmt.Errorf("parsing %s: %w", args[0], err)
			}
			b, err := envfile.Parse(args[1])
			if err != nil {
				return fmt.Errorf("parsing %s: %w", args[1], err)
			}

			entries := differ.Diff(a, b)

			if jsonOutput {
				return json.NewEncoder(os.Stdout).Encode(entries)
			}

			fmt.Print(differ.FormatDiff(entries, mask))
			return nil
		},
	}

	cmd.Flags().BoolVar(&mask, "mask", false, "Mask values")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	return cmd
}

func initCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init [path]",
		Short: "Generate .env.schema from existing .env",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "."
			if len(args) > 0 {
				path = args[0]
			}

			envPath := filepath.Join(path, ".env")
			vars, err := envfile.Parse(envPath)
			if err != nil {
				return fmt.Errorf("parsing .env: %w", err)
			}

			schemaPath := filepath.Join(path, ".env.schema")
			f, err := os.Create(schemaPath)
			if err != nil {
				return fmt.Errorf("creating schema: %w", err)
			}
			defer f.Close()

			for _, v := range vars {
				typ := inferType(v.Value)
				fmt.Fprintf(f, "# type: %s, required\n", typ)
				fmt.Fprintf(f, "%s=\n", v.Key)
			}

			fmt.Printf("Generated %s with %d entries\n", schemaPath, len(vars))
			return nil
		},
	}
}

func checkCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check [path]",
		Short: "Run all checks (validate + security)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "."
			if len(args) > 0 {
				path = args[0]
			}

			cfg := config.LoadOrDefault(filepath.Join(path, ".envguard.yaml"))
			hasErrors := false
			hasWarnings := false

			// Gitguard check
			finding := gitguard.CheckGitignore(path, cfg.EnvFile)
			if finding != nil {
				if finding.Severity == "error" {
					hasErrors = true
					color.Red("✗ %s", finding.Message)
				} else {
					hasWarnings = true
					color.Yellow("⚠ %s", finding.Message)
				}
			} else {
				color.Green("✓ %s is in .gitignore", cfg.EnvFile)
			}

			// Validate
			envPath := filepath.Join(path, cfg.EnvFile)
			if _, err := os.Stat(envPath); err == nil {
				vars, err := envfile.Parse(envPath)
				if err == nil {
					schemaPath := filepath.Join(path, cfg.SchemaFile)
					if _, err := os.Stat(schemaPath); err == nil {
						schema, err := validator.ParseSchema(schemaPath)
						if err == nil {
							results := validator.ValidateAgainstSchema(vars, schema)
							if validator.HasErrors(results) {
								hasErrors = true
							}
							if validator.HasWarnings(results) {
								hasWarnings = true
							}
							printResults(results)
						}
					}

					// Code validation
					s := scanner.New(cfg.IgnorePatterns)
					refs, err := s.Scan(path)
					if err == nil {
						results := validator.ValidateAgainstCode(vars, refs)
						if validator.HasErrors(results) {
							hasErrors = true
						}
						if validator.HasWarnings(results) {
							hasWarnings = true
						}
						printResults(results)
					}
				}
			}

			if hasErrors {
				os.Exit(2)
			}
			if hasWarnings {
				os.Exit(1)
			}

			color.Green("\n✓ All checks passed")
			return nil
		},
	}
}

func encryptCmd() *cobra.Command {
	var password string

	cmd := &cobra.Command{
		Use:   "encrypt [file]",
		Short: "Encrypt .env file",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if password == "" {
				password = os.Getenv("ENVGUARD_PASSWORD")
			}
			if password == "" {
				return fmt.Errorf("password required: use --password or ENVGUARD_PASSWORD env var")
			}

			cfg := config.LoadOrDefault(".envguard.yaml")
			envFile := cfg.EnvFile
			if len(args) > 0 {
				envFile = args[0]
			}
			err := envsync.EncryptFile(envFile, envFile+".enc", password)
			if err != nil {
				return fmt.Errorf("encrypting: %w", err)
			}

			fmt.Printf("Encrypted %s → %s.enc\n", envFile, envFile)
			return nil
		},
	}

	cmd.Flags().StringVar(&password, "password", "", "Encryption password")
	return cmd
}

func decryptCmd() *cobra.Command {
	var password string

	cmd := &cobra.Command{
		Use:   "decrypt [file]",
		Short: "Decrypt .env.enc file",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if password == "" {
				password = os.Getenv("ENVGUARD_PASSWORD")
			}
			if password == "" {
				return fmt.Errorf("password required: use --password or ENVGUARD_PASSWORD env var")
			}

			cfg := config.LoadOrDefault(".envguard.yaml")
			encFile := cfg.EnvFile + ".enc"
			outFile := cfg.EnvFile
			if len(args) > 0 {
				encFile = args[0]
				// Strip .enc suffix for output if present
				outFile = strings.TrimSuffix(encFile, ".enc")
				if outFile == encFile {
					outFile = encFile + ".decrypted"
				}
			}
			err := envsync.DecryptFile(encFile, outFile, password)
			if err != nil {
				return fmt.Errorf("decrypting: %w", err)
			}

			fmt.Printf("Decrypted %s → %s\n", encFile, outFile)
			return nil
		},
	}

	cmd.Flags().StringVar(&password, "password", "", "Decryption password")
	return cmd
}

func hookCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hook",
		Short: "Manage git hooks",
	}

	install := &cobra.Command{
		Use:   "install",
		Short: "Install pre-commit hook",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := gitguard.InstallHook("."); err != nil {
				return fmt.Errorf("installing hook: %w", err)
			}
			fmt.Println("Pre-commit hook installed successfully")
			return nil
		},
	}

	cmd.AddCommand(install)
	return cmd
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("envguard %s\n", version)
		},
	}
}

func printResults(results []validator.Result) {
	for _, r := range results {
		switch r.Severity {
		case validator.SeverityError:
			color.Red("  ✗ [%s] %s", r.Key, r.Message)
		case validator.SeverityWarning:
			color.Yellow("  ⚠ [%s] %s", r.Key, r.Message)
		case validator.SeverityInfo:
			color.Cyan("  ℹ [%s] %s", r.Key, r.Message)
		}
	}
}

func inferType(value string) string {
	if value == "" {
		return "string"
	}
	lower := strings.ToLower(value)
	if lower == "true" || lower == "false" || lower == "yes" || lower == "no" {
		return "bool"
	}
	if _, err := strconv.Atoi(value); err == nil {
		n, _ := strconv.Atoi(value)
		if n >= 1 && n <= 65535 {
			return "port"
		}
		return "int"
	}
	if strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") {
		return "url"
	}
	if strings.Contains(value, "@") && strings.Contains(value, ".") {
		return "email"
	}
	return "string"
}
