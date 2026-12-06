# wat

`wat` ships repository checks and agent hooks as modules compiled into the CLI
and installs them into Claude Code, GitHub Copilot, and Cursor. A repository
turns modules on with TOML files in `.wat/`; the same checks run in CI and
locally. Its CLI initializes, installs, runs, checks, and diagnoses a
repository's modules. wat's Go packages are internal: modules are added to wat
itself rather than imported from outside.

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
into wat. A file's presence enables its module, and each check and each hook is
turned on or off in it:

```toml
[checks.file-size]
enabled = true

[hooks.guard]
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
the events that the enabled hooks of the enabled modules handle, and keeps all
other entries. Re-run it after enabling or disabling a module or a hook.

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

## Documentation

`wat help` and `wat <command> -h` describe the CLI. The package godoc, read
with `go doc` from a checkout, describes the internal packages; each native
agent package overview describes what its agent does with hook output and links
the agent's hook documentation. [Architecture](docs/architecture.md) explains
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
