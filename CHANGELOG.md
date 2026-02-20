# Changelog

All notable changes to this project will be documented in this file.

## [0.1.0] - 2026-02-20

### Added
- Code scanner for 5 languages (JS/TS, Python, Go, Rust, Docker)
- .env file parser (quotes, multiline, comments, export prefix, interpolation)
- Schema validation with type checking (string, int, bool, url, email, port, enum)
- Cross-validation: .env vs code usage (find missing/unused vars)
- Auto-generate .env.schema from existing .env with type inference
- Diff two .env files with color-coded output and value masking
- Git guard: .gitignore check + secret pattern detection (AWS keys, private keys, JWTs)
- AES-256-GCM encrypted .env sync for git-safe sharing
- Pre-commit hook installation
- CLI commands: scan, validate, diff, init, check, encrypt, decrypt, hook install, version
- JSON output format for CI integration
- Exit codes: 0=clean, 1=warnings, 2=errors
- .envguard.yaml project configuration
- Comprehensive test suites for all packages
- CI with GitHub Actions (lint, test, build on macOS + Ubuntu)
- GoReleaser for cross-platform binary releases
- Full documentation: README, ARCHITECTURE.md, CONTRIBUTING.md
