# Contributing to wat

[AGENTS.md](AGENTS.md) holds the repository's rules for people and coding agents alike: the references to read, the patterns to copy, how to start, write and finish a change, and what done means. Read it before your first change.

## Development environment

The module requires Go 1.27.4. The pinned Linux [Dev Container](.devcontainer/README.md) is the authoritative environment for the full check; a local Go toolchain is enough for editing and focused tests. Outside the container, install the pinned linter:

```bash
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
```

Before opening a pull request:

```bash
go vet ./...
go test ./...
golangci-lint run ./...
go build ./cmd/wat
```

CI also runs `govulncheck`, and runs the tests and build on Windows.

## Pull requests

Use [conventional commits](.agents/skills/conventional-commits/SKILL.md). A pull request summarizes the whole branch, calls out user-visible behavior and compatibility, lists the verification performed, and includes the godoc, guide and [changelog](.agents/skills/changelog/SKILL.md) updates the change needs.
