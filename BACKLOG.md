# BACKLOG — envguard

## Current Sprint: P0 — Full Feature Build

### Code Scanner (internal/scanner/)
- [ ] EG-01: Scan source code for env var usage (os.Getenv, process.env, etc.)
- [ ] EG-02: Support JavaScript/TypeScript (process.env.X, import.meta.env.X)
- [ ] EG-03: Support Python (os.environ, os.getenv, dotenv)
- [ ] EG-04: Support Go (os.Getenv, os.LookupEnv, viper)
- [ ] EG-05: Support Rust (std::env::var, dotenv)
- [ ] EG-06: Support Docker (ENV, ARG in Dockerfile, docker-compose.yml)
- [ ] EG-07: Recursive directory scanning with .gitignore respect

### Validator (internal/validator/)
- [ ] EG-08: Parse .env files (handle quotes, multiline, comments, exports)
- [ ] EG-09: Schema definition format (.env.schema or .env.example with types)
- [ ] EG-10: Type validation (string, int, bool, url, email, port, enum)
- [ ] EG-11: Required/optional field marking
- [ ] EG-12: Validate .env against schema — report missing/invalid vars
- [ ] EG-13: Validate .env against code — report unused vars and missing vars
- [ ] EG-14: Auto-generate schema from existing .env file

### Differ (internal/differ/)
- [ ] EG-15: Diff two .env files — show added, removed, changed vars
- [ ] EG-16: Diff .env against schema — show missing/extra vars
- [ ] EG-17: Color-coded terminal output (green=added, red=removed, yellow=changed)
- [ ] EG-18: Mask secret values in diff output (show key names, hide values)

### Git Guard (internal/gitguard/)
- [ ] EG-19: Scan git history for accidentally committed secrets
- [ ] EG-20: Check if .env is in .gitignore
- [ ] EG-21: Pre-commit hook integration (validate before commit)
- [ ] EG-22: Detect common secret patterns (API keys, tokens, passwords)

### Sync (internal/sync/)
- [ ] EG-23: Encrypted .env sync file (.env.enc) for git-safe sharing
- [ ] EG-24: Encrypt/decrypt with password or key file
- [ ] EG-25: Merge changes from encrypted file into local .env

### CLI Commands (cmd/envguard/)
- [ ] EG-26: `envguard scan` — scan code for env var usage
- [ ] EG-27: `envguard validate` — validate .env against schema or code
- [ ] EG-28: `envguard diff <file1> <file2>` — diff two env files
- [ ] EG-29: `envguard diff --schema` — diff .env against schema
- [ ] EG-30: `envguard init` — generate .env.schema from existing .env
- [ ] EG-31: `envguard check` — run all checks (validate + gitguard)
- [ ] EG-32: `envguard encrypt` / `envguard decrypt` — sync helpers
- [ ] EG-33: `envguard hook install` — install pre-commit hook
- [ ] EG-34: `envguard version` — version info with ldflags
- [ ] EG-35: JSON/table/plain output formats
- [ ] EG-36: Exit codes for CI integration (0=ok, 1=warnings, 2=errors)

### Config (internal/config/)
- [ ] EG-37: Config file (.envguard.yaml) for project-specific settings
- [ ] EG-38: Configurable ignore patterns, custom secret patterns, scan paths

## P1 — Documentation & CI
- [ ] EG-39: README.md — comprehensive docs
- [ ] EG-40: CONTRIBUTING.md
- [ ] EG-41: CHANGELOG.md
- [ ] EG-42: GitHub Actions CI — lint, test, build, release
- [ ] EG-43: GitHub issue templates
- [ ] EG-44: docs/ARCHITECTURE.md
- [ ] EG-45: GoReleaser config
- [ ] EG-46: Makefile with ldflags

## P2 — Nice to Have
- [ ] EG-47: VS Code extension for inline validation
- [ ] EG-48: Watch mode — validate on file changes
- [ ] EG-49: Homebrew tap
- [ ] EG-50: Integration with popular frameworks (Next.js, Django, Rails)
