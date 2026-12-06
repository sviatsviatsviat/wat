# wat

`wat` ships repository checks and agent hooks as modules compiled into the CLI
and installs them into Claude Code, GitHub Copilot, and Cursor. A repository
turns modules on with TOML files in `.wat/`; the same checks run in CI and
locally. It provides:

- a CLI that initializes, installs, runs, checks, and diagnoses a repository's
  modules;
- a portable SDK for behavior shared by all three agents, used to write wat's
  modules;
- native SDKs for agent-specific events and response fields.

The project currently requires Go 1.26. The design is recorded in
[ADR-0001](docs/decisions/0001-built-in-modules.md). wat does not ship modules
yet, so `wat init` writes no module files and `wat check` and `wat hook` have
nothing to run until modules land.

## Quick start

Install the CLI:

```bash
go install github.com/sviatsviatsviat/wat/cmd/wat@v0.4.0-alpha
```

From a repository checkout, `go install ./cmd/wat` also works (build with VCS
stamping enabled).

From the repository where you want hooks and checks:

```bash
wat init
```

`wat init` creates `.wat/` with one `<module>.toml` for every module compiled
into wat. A file's presence enables its module, and each check is turned on or
off in it:

```toml
[checks.file-size]
enabled = true
```

Edit the files, or delete one to disable its module, then install the hooks
and verify the setup:

```bash
wat install
wat doctor
```

`wat install` writes `wat hook --agent <agent> --event <event>` entries into
`.claude/settings.json`, `.github/hooks/wat.json` and `.cursor/hooks.json` for
the events that the enabled modules handle, and keeps all other entries. Re-run
it after enabling or disabling a module.

Run the checks, for example in CI:

```bash
wat check
```

Run commands from a directory inside the target repository, or set
`WAT_PROJECT_DIR` to its root.

## Commands

`wat init`, `wat install`, `wat hook`, `wat check`, `wat doctor` and
`wat version`. Agents invoke `wat hook`; you run the others.
`wat help` describes them, project discovery and the exit codes; `wat <command> -h`
gives a command's behavior and flags.

## SDKs

wat's built-in modules are written with its SDKs; the SDKs are not yet
restructured as internal packages.

[`sdk/agnostic`](sdk/agnostic/) is for behavior that must work across all
agents. It normalizes lifecycle, prompt, tool, subagent, stop, and compaction
events and maps portable results back to each native protocol.

[`sdk/claude`](sdk/claude/), [`sdk/copilot`](sdk/copilot/), and
[`sdk/cursor`](sdk/cursor/) are for a native event or response field that
cannot be represented portably. Portable and native registrations can coexist
in one module's `Hooks`.

[`sdk/run`](sdk/run/) dispatches an event to the registered handlers, which is
what `wat hook` does, and inspects registrations, which is how `wat install`
learns the events to install.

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
