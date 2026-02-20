# Architecture

## Overview

EnvGuard is a modular Go CLI with each feature isolated in its own package:

```
┌──────────────┐     ┌──────────────────────────────────────┐
│   cmd/       │────▶│  internal/                           │
│  (Cobra CLI) │     │                                      │
│              │     │  envfile/   → Parse .env files        │
│  scan        │────▶│  scanner/  → Find vars in code       │
│  validate    │────▶│  validator/→ Schema + code validation │
│  diff        │────▶│  differ/   → Compare env files       │
│  check       │────▶│  gitguard/ → Security scanning       │
│  encrypt     │────▶│  sync/     → AES-256 encrypt/decrypt │
│  init        │     │  config/   → .envguard.yaml          │
└──────────────┘     └──────────────────────────────────────┘
```

## Components

### envfile (Parser)
Parses `.env` files into structured `[]EnvVar`. Handles quotes, multiline values, comments, export prefix, empty values, and variable interpolation detection.

### scanner (Code Scanner)
Walks directories recursively (respecting `.gitignore`), applies language-specific regex patterns to find env var references. Each language has its own file with registered patterns. Returns deduplicated `[]EnvReference`.

### validator
Two validation modes:
- **Schema validation**: Parse `.env.schema` (comments contain type metadata), validate each var's value against its declared type
- **Code validation**: Cross-reference `.env` vars with scanner results to find missing/unused vars

### differ
Compares two `[]EnvVar` lists, producing `[]DiffEntry` with status (Added/Removed/Changed/Unchanged). Supports value masking for secure output.

### gitguard
Security checks: verifies `.env` is in `.gitignore`, scans files for common secret patterns (AWS keys, private keys, JWTs, generic tokens).

### sync (Crypto)
AES-256-GCM encryption with scrypt password derivation. Encrypts `.env` → `.env.enc` for safe git storage.

### config
Loads `.envguard.yaml` for project-specific settings. Falls back to sensible defaults when no config exists.

## Data Flow

1. **Scan**: Walk files → match patterns → collect `[]EnvReference`
2. **Parse**: Read `.env` → tokenize → `[]EnvVar`
3. **Validate**: Compare EnvVars against schema types AND/OR code references
4. **Report**: Structured results with severity levels (error/warning/info)
