# wat

`wat` lets you write one Go hook project and run it under Claude Code, GitHub
Copilot, and Cursor. It provides:

- a CLI that scaffolds, builds, installs, tests, and diagnoses hook projects;
- a portable SDK for behavior shared by all three agents;
- native SDKs for agent-specific events and response fields.

The project currently requires Go 1.26.

The accepted direction is to ship hooks and checks as modules compiled into
`wat`, configured by TOML files in `.wat/`; see
[ADR-0001](docs/decisions/0001-built-in-modules.md). `wat check` is the first
step; hook projects work as described below until the rest lands.

## Quick start

Install the CLI:

```bash
go install github.com/sviatsviatsviat/wat/cmd/wat@v0.4.0-alpha
```

From a repository checkout, `go install ./cmd/wat` also works (build with VCS
stamping enabled).

From the repository where you want hooks:

```bash
wat init
wat install
wat doctor
```

`wat init` creates an independent Go module in `.wat/`. Its `hooks.go` exports
the registrations that `wat install` inspects and installs:

```go
package hooks

import (
	"context"

	"github.com/sviatsviatsviat/wat/sdk/agnostic"
	"github.com/sviatsviatsviat/wat/sdk/run"
)

// Hooks is the hook project's public contract with wat.
var Hooks = []run.Hooks{
	agnostic.UseHooks().OnSessionStart(func(ctx context.Context, hook agnostic.SessionStartEvent, r agnostic.SessionStartResults) (agnostic.SessionStartResult, error) {
		return r.Context("wat hooks are active"), nil
	}),
}
```

Returning `nil` means that a handler has no opinion. Response-producing
handlers receive a hook-specific result builder; observe-only handlers return
only an error.

Test the hook without starting an agent. `wat init` seeds
`.wat/testdata/<agent>/session_start.json` with an expect sidecar:

```bash
wat test --agent cursor --fixture .wat/testdata/cursor/session_start.json
```

Run the command from a directory inside the target project, or set
`WAT_PROJECT_DIR` to its root.

## Commands

`wat init`, `wat install`, `wat run`, `wat test`, `wat check`, `wat doctor` and
`wat version`.
`wat help` describes them, project discovery and the exit codes; `wat <command> -h`
gives a command's behavior and flags.

## Choose an SDK

Use [`sdk/agnostic`](sdk/agnostic/) when the behavior must work across all
agents. It normalizes lifecycle, prompt, tool, subagent, stop, and compaction
events and maps portable results back to each native protocol.

Use [`sdk/claude`](sdk/claude/), [`sdk/copilot`](sdk/copilot/), or
[`sdk/cursor`](sdk/cursor/) when you need a native event or response field that
cannot be represented portably. Portable and native registrations can coexist
in the same `Hooks` slice.

Use [`sdk/run`](sdk/run/) only when building a standalone hook executable or
inspecting registrations programmatically. The `wat` CLI generates this
bootstrap for `.wat/` projects.

## Documentation

The SDK is documented in godoc; each package overview lists its registration
methods:

```bash
go doc github.com/sviatsviatsviat/wat/sdk/agnostic
go doc github.com/sviatsviatsviat/wat/sdk/claude
go doc github.com/sviatsviatsviat/wat/sdk/copilot
go doc github.com/sviatsviatsviat/wat/sdk/cursor
go doc github.com/sviatsviatsviat/wat/sdk/run
```

Each native package overview also describes what its agent does with hook
output and links the agent's hook documentation. [Architecture](docs/architecture.md) explains
the package design, [Contributing](CONTRIBUTING.md) how to make a change, and the
[Changelog](CHANGELOG.md) what each release changed.

## Development

```bash
go vet ./...
go test ./...
golangci-lint run ./...
go build ./cmd/wat
```

The repository also provides a pinned Linux development environment in
[`.devcontainer/`](.devcontainer/README.md). People and coding agents follow
[AGENTS.md](AGENTS.md).

## License

Apache License 2.0. See [LICENSE](LICENSE).
