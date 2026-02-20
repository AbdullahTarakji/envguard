# Contributing to envguard

Thanks for wanting to contribute! 🎉

## Quick Start

```bash
git clone https://github.com/AbdullahTarakji/envguard.git
cd envguard
go mod download
go build -o envguard ./cmd/envguard
go test ./...
```

## Development Workflow

1. Fork the repo
2. Create a feature branch from `develop`: `git checkout -b feature/my-feature develop`
3. Make your changes with tests
4. Run `go test ./...` and `golangci-lint run`
5. Commit with conventional commits
6. Push and open a PR against `develop`

## Commit Messages

We use [Conventional Commits](https://www.conventionalcommits.org/):
- `feat:` — new feature
- `fix:` — bug fix
- `docs:` — documentation
- `test:` — tests
- `refactor:` — code restructuring
- `chore:` — maintenance

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
