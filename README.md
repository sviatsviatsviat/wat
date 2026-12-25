# wat

`wat` ships repository checks, and a git hook, as modules compiled into the CLI. A repository configures them in one `.wat.json` file at its root; the same checks run in CI and locally. A check fails on a finding, or only warns of what a reviewer should judge, such as a new inline exemption. wat's Go packages are internal: modules are added to wat itself rather than imported from outside.

The checks read the repository through git, so run them in a git checkout.

The [Changelog](CHANGELOG.md) lists what each release changed.

## Quick start

Install the CLI without Go on Linux or macOS. The script downloads the newest release for your machine, checks it against the release's `sha256sums.txt` and puts `wat` in `~/.local/bin`:

```bash
curl -fsSL https://raw.githubusercontent.com/sviatsviatsviat/wat/main/install.sh | sh
```

Set `WAT_VERSION` (a release tag such as `v0.11.0`) to pick a release and `WAT_INSTALL_DIR` to pick the directory. On Windows, or to install by hand, download the archive and `sha256sums.txt` from the [releases page](https://github.com/sviatsviatsviat/wat/releases), verify the checksum and put `wat` or `wat.exe` on your `PATH`.

With Go, install a release from source instead:

```bash
go install github.com/sviatsviatsviat/wat/cmd/wat@v0.11.0
```

From a repository checkout, `go install ./cmd/wat` also works (build with VCS stamping enabled).

From the repository where you want the checks:

```bash
wat init
```

`wat init` writes `.wat.json` with every module compiled into wat and the settings in effect, and rewrites an existing valid file with the values it holds merged into the defaults; it leaves an invalid file untouched. The top-level keys of the file are module names, except `base`, which [names a branch](#the-base-of-a-branch). Every module is on and every check of a module is on until the file sets `"enabled": false` for it. A check's object also holds the settings that check declares; a key the object omits keeps its default, and an unknown key or an invalid value is a configuration error. The hooks of a module share the settings in its `hooks` object, which follows the same rules:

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

Edit the file, then verify the setup:

```bash
wat doctor
```

Releases up to v0.10.0 had hooks for Claude Code, GitHub Copilot and Cursor. After an upgrade from one of them, first bring `.wat.json` up to date, as the [Changelog](CHANGELOG.md) says, since `wat` refuses a file with settings it does not know. Then run `wat install`: it removes the `wat hook` entries, which no module handles any more, from `.claude/settings.json`, `.github/hooks/wat.json` and `.cursor/hooks.json`, and keeps all other entries.

Run the checks, for example in CI:

```bash
wat check
```

`wat check` exits 0 when all selected checks pass and 1 when it reports findings or encounters an error. A warning does not change the exit code. In GitHub Actions each warning is also printed as a workflow command, which shows it on the pull request.

### The base of a branch

`guard.exemptions`, `dependencies.added` and `decisions.accepted` judge what the branch changed since it left its base, uncommitted and untracked files included, and only warn. The base is `--base <ref>`, or without it the `base` of `.wat.json`, `main` by default. These checks fail when it names no commit, so in CI fetch the history and pass the base of the pull request:

```yaml
- uses: actions/checkout@v7.0.1
  with:
    fetch-depth: 0
- run: wat check --base "origin/${{ github.base_ref || 'main' }}"
```

Whether these checks run, and their settings, come from the `.wat.json` of the base, so that a branch cannot switch off its own warnings there. The `base` setting itself comes from the branch, which can change it: CI that relies on the warnings has to pass `--base`. When that file is not valid for the wat that runs, as after an upgrade that renames a setting, the branch is judged by its own `.wat.json`, and a warning says so.

Run commands in the repository root: wat reads `.wat.json` from the current directory only, and without it every module runs with its defaults.

## Commands

`wat init`, `wat install`, `wat hook`, `wat check`, `wat doctor` and `wat version`. A git hook script invokes `wat hook`; you run the others. `wat --help` lists them and describes where it looks for `.wat.json` and the exit codes; `wat <command> --help` gives a command's behavior and flags.

## Modules

The one hook is git's commit-msg, which a script in the repository runs. The checks marked with * only warn.

| Module | Checks | Hooks | What it guards |
|---|---|---|---|
| [`agentContext`](docs/modules/agentContext.md) | `agentsImport`, `skills` | | `CLAUDE.md` imports `@AGENTS.md`; skills in the configured directories are valid |
| [`docs`](docs/modules/docs.md) | `links` | | Relative Markdown links point to files of the repository |
| [`files`](docs/modules/files.md) | `size` | | Tracked files stay under a size limit |
| [`decisions`](docs/modules/decisions.md) | `records`, `accepted`* | | Decision records follow MADR; a change to an accepted one is reported |
| [`versions`](docs/modules/versions.md) | `actions`, `node` | | GitHub Actions, and the dependencies and tools of a Node project, are pinned to exact versions |
| [`commits`](docs/modules/commits.md) | | commit-msg | Commit messages are conventional commits |
| [`guard`](docs/modules/guard.md) | `exemptions`* | | Suppressing or weakening a check is reported |
| [`dependencies`](docs/modules/dependencies.md) | `added`* | | Adding a dependency is reported |

Each module's page explains its checks, hooks and settings; `wat init` writes every setting, with its default, into `.wat.json`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

Apache License 2.0. See [LICENSE](LICENSE). The binary includes [Kong](https://github.com/alecthomas/kong), under the MIT License; see [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).
