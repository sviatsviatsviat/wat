# wat

`wat` ships repository checks and agent hooks as modules compiled into the CLI and installs them into Claude Code, GitHub Copilot, and Cursor. A repository configures them in one `.wat.json` file at its root; the same checks run in CI and locally. Its CLI initializes, installs, runs, checks, and diagnoses a repository's modules. wat's Go packages are internal: modules are added to wat itself rather than imported from outside.

wat ships these modules, with checks or hooks:

- `agentContext`: `agentsImport` requires `CLAUDE.md` to import `@AGENTS.md`; `skills` checks the skills in `.agents/skills` and that `.claude/skills` is a symlink to them.
- `docs`: `links` reports relative links in Markdown files that point to no file of the repository.
- `files`: `size` reports regular files git tracks that are larger than `maxKib` KiB (default 512), except those matching a glob in `exempt`.
- `decisions`: `records` checks that architecture decision records in `dir` (default `docs/decisions`) follow the MADR minimal template with pros and cons, are numbered without gaps and name no source code. Its hooks ask the user before an agent edits an accepted record, one that `base` (default `main`) already holds, and before the agent finishes report a record the branch modified or deleted since `base`. On Cursor, which does not enforce an ask, the first hook only informs and the second still reports. The `hooks` object of the module in `.wat.json` sets `base`, `records` (globs, default `docs/decisions/*.md`; empty switches the guard off) and `cite`.
- `changelog`: `format` reports where `CHANGELOG.md` departs from Keep a Changelog 1.1.0. `versionSource` (default `none`) also compares the releases with `package.json` or the git tags, and `vPrefix` (default `false`) makes release headings `## [vX.Y.Z] - YYYY-MM-DD`.
- `ciPins`: `actions` reports GitHub Actions workflow steps whose `uses:` does not pin an exact `@vN.N.N` tag.
- `exemptions`: hooks that ask the user before an agent suppresses or weakens a check, in an Edit or Write and, before the agent finishes, in anything the branch changed since `base` (default `main`). What counts comes from the `hooks` object of the module in `.wat.json`, which wat ships with no language patterns, so a repository lists its own inline exemptions, ignore files and config files; the defaults protect wat's own `.wat.json` and hook entries. On Cursor the PreTool guard only informs, since Cursor does not enforce an ask; the Stop scan still reports the change.
- `dependencies`: a hook that asks the user before an agent adds a dependency, with a shell command that matches one of `commands` or with an Edit or Write that adds a name to a `manifest` file. Both lists are in the `hooks` object of the module in `.wat.json`, which wat ships empty, so the hook does nothing until a repository names its commands and manifests. On Cursor, which does not enforce an ask, it only informs.

The checks read the repository through git, so run them in a git checkout.

## Quick start

Install the CLI without Go on Linux or macOS. The script downloads the newest release for your machine, checks it against the release's `sha256sums.txt` and puts `wat` in `~/.local/bin`:

```bash
curl -fsSL https://raw.githubusercontent.com/sviatsviatsviat/wat/main/install.sh | sh
```

Set `WAT_VERSION` (a release tag such as `v0.4.0-alpha`) to pick a release and `WAT_INSTALL_DIR` to pick the directory. On Windows, or to install by hand, download the archive and `sha256sums.txt` from the [releases page](https://github.com/sviatsviatsviat/wat/releases), verify the checksum and put `wat` or `wat.exe` on your `PATH`.

With Go, install a release from source instead:

```bash
go install github.com/sviatsviatsviat/wat/cmd/wat@v0.4.0-alpha
```

From a repository checkout, `go install ./cmd/wat` also works (build with VCS stamping enabled).

From the repository where you want hooks and checks:

```bash
wat init
```

`wat init` writes `.wat.json` with every module compiled into wat and the settings in effect, and rewrites an existing valid file with the values it holds merged into the defaults; it leaves an invalid file untouched. The top-level keys of the file are module names. Every module is on and every check of a module is on until the file sets `"enabled": false` for it. A check's object also holds the settings that check declares; a key the object omits keeps its default, and an unknown key or an invalid value is a configuration error. The hooks of a module share the settings in its `hooks` object, which follows the same rules:

```json
{
  "files": {
    "size": {
      "maxKib": 1024,
      "exempt": ["pnpm-lock.yaml", "testdata/**"]
    }
  },
  "docs": {
    "enabled": false
  }
}
```

Edit the file, then install the hooks and verify the setup:

```bash
wat install
wat doctor
```

`wat install` writes `wat hook --agent <agent> --event <event>` entries into `.claude/settings.json`, `.github/hooks/wat.json` and `.cursor/hooks.json` for the events that the hooks of the enabled modules handle, and keeps all other entries. Re-run it after enabling or disabling a module.

Run the checks, for example in CI:

```bash
wat check
```

`wat check` exits 0 when all selected checks pass and 1 when it reports findings or encounters an error.

Run commands in the repository root: wat reads `.wat.json` from the current directory only, and without it every module runs with its defaults.

## Commands

`wat init`, `wat install`, `wat hook`, `wat check`, `wat doctor` and `wat version`. Agents invoke `wat hook`; you run the others. `wat --help` lists them and describes where it looks for `.wat.json` and the exit codes; `wat <command> --help` gives a command's behavior and flags.

## Documentation

`wat --help` and `wat <command> --help` describe the CLI. The package godoc, read with `go doc` from a checkout, describes the internal packages; each native agent package overview describes what its agent does with hook output and links the agent's hook documentation. [Architecture](docs/architecture.md) explains the package design, [Contributing](CONTRIBUTING.md) how to make a change, and the [Changelog](CHANGELOG.md) what each release changed.

## Development

```bash
./scripts/build.sh
./scripts/check.sh
```

The repository also provides a pinned Linux development environment in [`.devcontainer/`](.devcontainer/README.md). People and coding agents follow [AGENTS.md](AGENTS.md).

## License

Apache License 2.0. See [LICENSE](LICENSE). The binary includes [Kong](https://github.com/alecthomas/kong), under the MIT License; see [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).
