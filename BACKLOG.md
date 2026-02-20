# BACKLOG — envguard

## Current Sprint: P0 ✅ — Full Feature Build

### Code Scanner (internal/scanner/)
- [x] EG-01: Scan source code for env var usage (os.Getenv, process.env, etc.)
- [x] EG-02: Support JavaScript/TypeScript (process.env.X, import.meta.env.X)
- [x] EG-03: Support Python (os.environ, os.getenv, dotenv)
- [x] EG-04: Support Go (os.Getenv, os.LookupEnv, viper)
- [x] EG-05: Support Rust (std::env::var, dotenv)
- [x] EG-06: Support Docker (ENV, ARG in Dockerfile, docker-compose.yml)
- [x] EG-07: Recursive directory scanning with .gitignore respect

### Validator (internal/validator/)
- [x] EG-08: Parse .env files (handle quotes, multiline, comments, exports)
- [x] EG-09: Schema definition format (.env.schema or .env.example with types)
- [x] EG-10: Type validation (string, int, bool, url, email, port, enum)
- [x] EG-11: Required/optional field marking
- [x] EG-12: Validate .env against schema — report missing/invalid vars
- [x] EG-13: Validate .env against code — report unused vars and missing vars
- [x] EG-14: Auto-generate schema from existing .env file

### Differ (internal/differ/)
- [x] EG-15: Diff two .env files — show added, removed, changed vars
- [x] EG-16: Diff .env against schema — show missing/extra vars
- [x] EG-17: Color-coded terminal output (green=added, red=removed, yellow=changed)
- [x] EG-18: Mask secret values in diff output (show key names, hide values)

### Git Guard (internal/gitguard/)
- [x] EG-19: Scan git history for accidentally committed secrets
- [x] EG-20: Check if .env is in .gitignore
- [x] EG-21: Pre-commit hook integration (validate before commit)
- [x] EG-22: Detect common secret patterns (API keys, tokens, passwords)

### Sync (internal/sync/)
- [x] EG-23: Encrypted .env sync file (.env.enc) for git-safe sharing
- [x] EG-24: Encrypt/decrypt with password or key file
- [x] EG-25: Merge changes from encrypted file into local .env

### CLI Commands (cmd/envguard/)
- [x] EG-26: `envguard scan` — scan code for env var usage
- [x] EG-27: `envguard validate` — validate .env against schema or code
- [x] EG-28: `envguard diff <file1> <file2>` — diff two env files
- [x] EG-29: `envguard diff --schema` — diff .env against schema
- [x] EG-30: `envguard init` — generate .env.schema from existing .env
- [x] EG-31: `envguard check` — run all checks (validate + gitguard)
- [x] EG-32: `envguard encrypt` / `envguard decrypt` — sync helpers
- [x] EG-33: `envguard hook install` — install pre-commit hook
- [x] EG-34: `envguard version` — version info with ldflags
- [x] EG-35: JSON/table/plain output formats
- [x] EG-36: Exit codes for CI integration (0=ok, 1=warnings, 2=errors)

### Config (internal/config/)
- [x] EG-37: Config file (.envguard.yaml) for project-specific settings
- [x] EG-38: Configurable ignore patterns, custom secret patterns, scan paths

## P1 — Documentation & CI ✅
- [x] EG-39: README.md — comprehensive docs
- [x] EG-40: CONTRIBUTING.md
- [x] EG-41: CHANGELOG.md
- [x] EG-42: GitHub Actions CI — lint, test, build, release
- [x] EG-43: GitHub issue templates
- [x] EG-44: docs/ARCHITECTURE.md
- [x] EG-45: GoReleaser config
- [x] EG-46: Makefile with ldflags

## P2 — Nice to Have
- [x] EG-47: VS Code extension for inline validation
- [x] EG-48: Watch mode — validate on file changes
- [x] EG-49: Homebrew tap
- [x] EG-50: Integration with popular frameworks (Next.js, Django, Rails)
