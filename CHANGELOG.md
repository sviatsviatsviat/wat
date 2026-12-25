# Changelog

All notable user-visible changes to wat are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The project intends to use [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [v0.13.0] - 2026-12-25

### Changed

- The commit message check that replaces the `commits` module, `conventional-commits check`, accepts the subjects that git writes itself: `fixup! `, `squash! `, `amend! `, `Revert "` and `Reapply "`, and a merge that names a quoted ref, such as `Merge branch 'topic'`. The `commits` module refused them. The six types and the rule about the trailing period are the same.
- `wat doctor` no longer suggests running `wat install` again when wat is not on PATH, or for an entry whose command does not parse or names another agent, since `wat install` keeps those and writes no command any more; it says `put wat on PATH`, or `fix or remove the command in the config file`.

### Removed

- **Breaking:** the `commits` module and its `commit-msg` check are gone. Delete the `commits` key from `.wat.json`, which is now an error (`no module named "commits"`). Its `scopes` option has no counterpart in `.wat.json`: pass the scopes to the new check as `--scopes=a,b` in the hook script.
- **Breaking:** the `wat hook` command is gone, with `--agent git` and the whole hook runner, since the `commits` module was the last one that used it.
- **Breaking:** a `commit-msg` script that runs `wat hook --agent git --event commit-msg <"$1"` now fails. Replace that line by `exec conventional-commits check <"$1"` with the [conventional-commits tool](https://github.com/sviatsviatsviat/opinionated/tree/main/conventional-commits) installed, or by `exec go run github.com/sviatsviatsviat/opinionated/conventional-commits@v0.1.0 check <"$1"` with Go.
- **Breaking:** an entry that releases up to v0.10.0 wrote into the config of an agent and you have not removed now fails on every event with `unexpected argument hook` and exit 1, where it used to warn and exit 0; an agent can take that exit code for a denied call. Delete the `commits` key first, as `wat install` refuses an invalid `.wat.json`, and then run `wat install` once.

## [v0.12.0] - 2026-12-25

### Removed

- **Breaking:** the `decisions` module and its checks `decisions.records` and `decisions.accepted` are gone. Delete the `decisions` key from `.wat.json`, which is now an error (`no module named "decisions"`), and `decisions.records` and `decisions.accepted` where a script names them in `wat check`.
- To keep checking decision records, run `adr check git <base>` of the [adr tool](https://github.com/sviatsviatsviat/opinionated/tree/main/adr) instead, such as `adr check git origin/main`. It reports the format problems `decisions.records` did, except records outside the directory, and warns of a changed accepted record, as `decisions.accepted` did. In CI, fetch the history up to the base.
- `decisions.accepted` also watched files that were not records, such as `AGENTS.md`. To be warned when a branch changes such a file, list it in `guard.exemptions.protectedFiles`.

## [v0.11.0] - 2026-12-25

### Added

- A check can report a warning beside its findings. `wat check` prints it as `module.check: warning: where: message`, and a run with only warnings exits 0. In GitHub Actions each warning is also printed as a `::warning` workflow command, which shows it on the pull request without a token.
- Three checks judge what a branch changed since it left its base, uncommitted and untracked files included, and only warn: `guard.exemptions` (inline exemptions, weakened or removed config values, values added near a skip list and changed protected files), `dependencies.added` (names added to a manifest) and `decisions.accepted` (accepted records changed or deleted). Each warning names the file, the line where there is one, what was found and what it may indicate. The checks are on by default and fail when the base names no commit.
- `wat check --base <ref>` and the top-level `base` key of `.wat.json`, `main` by default, name the base that these checks compare the branch with; in CI, fetch the history and pass the base of the pull request, such as `origin/main`. Whether the checks run, and their settings, come from the `.wat.json` of the base, so a branch cannot switch off its own warnings; it can change its `base` key, which `--base` overrides. When that file is not valid for the wat that runs, the branch is judged by its own `.wat.json`, and a warning says so.

### Removed

- **Breaking:** the hooks of the `guard`, `dependencies` and `decisions` modules are gone, and with them every hook that wat had for Claude Code, Copilot and Cursor: nothing asks before a change, blocks a stop or a commit, or informs the agent any more. The three new checks report the same changes in `wat check`. First update `.wat.json`: rename the `hooks` object, which is now an error, to `exemptions` in `guard`, to `added` in `dependencies` and to `accepted` in `decisions`; delete `commands` from the one of `dependencies`, and move `base` from the one of `decisions` to the top level of the file. Then run `wat install` once to remove the `wat hook` entries from the agent configs; it does not run while `.wat.json` holds a setting that is an error.
- **Breaking:** the `--fail-closed` flag of `wat hook` is gone, and with it exit code 2: no hook for a coding agent is left that could deny. Remove the flag from a command that passes it; `wat install` still removes such an entry of an agent config.
- The default `config` entries of the `guard` module no longer list `.claude/settings.json`, `.github/hooks/wat.json` and `.cursor/hooks.json`, since wat writes no hook entries there any more. A `.wat.json` that lists them keeps them; delete them to avoid a warning when `wat install` removes the entries.

## [v0.10.0] - 2026-12-24

### Removed

- **Breaking:** the `changelog` module and its `format` check are gone. Delete the `changelog` key from `.wat.json`, which is now an error, and `changelog.format` where a script names it in `wat check`. To keep checking `CHANGELOG.md`, run `changelog check` of the [changelog tool](https://github.com/sviatsviatsviat/opinionated/tree/main/changelog) instead: it takes the `v` prefix from the oldest release rather than from `vPrefix`, and has no counterpart of `versionSource`, so it compares releases with neither `package.json` nor git tags.

## [v0.9.0] - 2026-12-19

### Added

- The `guard` module has a PostTool hook: after a Bash command, it judges the work tree against `HEAD` as the Stop scan does and gives the model each new finding as a message next to the command's result, so a protected file that a shell command changed is reported at once. The message blocks nothing, and the Stop scan still blocks once for the same finding. wat installs the hook as `PostToolUse` for Claude Code and Copilot and as `postToolUse` for Cursor; run `wat install` again to add it.
- The PreTool hook of the `guard` module asks before a Bash `git commit` while the work tree holds a change the module objects to (a protected file, an inline exemption, a weakening or removed config value), judged against `HEAD`: staged, unstaged and untracked files alike. It keeps no record, so a denied commit asks again.

### Changed

- **Breaking:** the `exemptions` module is now `guard`, and its `hooks.base` option is gone. Rename the `exemptions` key in `.wat.json` to `guard` and delete `base` from its `hooks` object; its page is `docs/modules/guard.md`. The Stop and SubagentStop scan of the module no longer compares the branch with `base`: it judges the uncommitted changes against `HEAD`, and a change that is already committed is not reported there; the commit gate judges the work tree before a Bash `git commit` runs, so a change committed any other way is reported by neither. The decisions module keeps its `base`.

### Fixed

- The Stop scan of the `guard` module reports a file again when it changes further after it was reported, where it reported a finding once however the file changed. A finding is now reported once for the same content of its file.
- The PreTool guards of the `guard` and `decisions` modules and the `dependencies` hook judge an edited file against the git work tree that holds the file. An agent in a linked git worktree that edits a file of the main checkout, or the reverse, was not asked about it, though v0.7.0 asked.

## [v0.8.0] - 2026-12-19

### Changed

- **Breaking:** the `ignoreFiles` option of the `hooks` object of the `exemptions` module is now `protectedFiles`, and any change to a file it matches asks the user, a removed line or a comment as much as an added line, where `ignoreFiles` asked only for an added line other than a comment. Rename the key in `.wat.json`; a `config` entry for such a file is no longer needed.

### Fixed

- `wat hook` runs the hooks of every module on the git work tree that holds the `cwd` of the event payload, not on the directory wat started in. In a linked git worktree, the Stop scan and the PreTool guards of the `exemptions` and `decisions` modules, and the `dependencies` hook, looked at the main checkout and missed the changes of the worktree. A `cwd` outside any work tree, or in another git repository such as a submodule, keeps the directory wat started in. wat still reads `.wat.json` from that directory.
- The Stop scan and the PreTool hook of the `exemptions` module report an inline exemption added next to one that was already there; they reported it only when the file, or the text an Edit replaces, held none.
- The `node` check of the `versions` module reports `.node-version: is missing` when the `devDependencies` of `package.json` list `@types/node`, which it passed without a word before. A project without `@types/node` still passes.

## [v0.7.0] - 2026-12-18

### Added

- The `commits` module: its hook for git's `commit-msg` rejects a commit whose subject is not a conventional commit with one of the types `feat`, `fix`, `refactor`, `test`, `docs` and `chore`, or that ends with a period. The `scopes` option of its `hooks` object lists the allowed scopes; empty, the default, allows any. A repository's `commit-msg` script runs it as `wat hook --agent git --event commit-msg <"$1"`, where `git` is a new value of `--agent`; `wat install` does not write that script.
- The `node` check of the `versions` module reports versions of a Node project that are not exact: each of the `dependencies` and `devDependencies` of the root `package.json` that is neither `N.N.N` nor a `github:<owner>/<repo>#vN.N.N` tag, a `packageManager` that is not `<name>@N.N.N` and a `.node-version` that is not `N.N.N`. It also reports an `@types/node` whose major version is not that of `.node-version`. A file or field that is missing is not reported. The check is on by default; set `versions.node.enabled` to `false` in a project that uses version ranges.

### Changed

- **Breaking:** the `ciPins` module is now `versions`, and its check `versions.actions`. Rename the `ciPins` key in `.wat.json`, and the check where a script names it in `wat check`.

## [v0.6.1] - 2026-12-18

### Fixed

- `wat version` of a release binary prints its tag without `+dirty`, which releases up to v0.6.0 appended.

## [v0.6.0] - 2026-12-18

### Added

- `agentContext.skills.dirs` lists the directories whose skills the `skills` check validates, such as `.claude/skills` for a Claude-only repository or `plugin/skills` for a plugin. Each is relative and inside the repository, and a directory that does not exist is skipped. The default is `[".agents/skills"]`.

### Changed

- **Breaking:** the `agentContext` `skills` check no longer requires `.claude/skills` to be a symlink to `../.agents/skills`, and no longer reports it when `.agents/skills` is missing. List `.claude/skills` in `skills.dirs` to validate it.
- The `agentContext` `skills` check now validates a skill that is a symlink to a directory, which it used to skip, and reports one that leads nowhere as `missing SKILL.md`.
- `wat install` names wat in hook commands as the bare `wat` when the `wat` on `PATH` is the one running the install, so the configs carry no machine-specific path and can be committed. Otherwise it writes the absolute path of the running wat, and no longer fails when `wat` is not on `PATH`; `--wat-path` still writes the path it is given. Run `wat install` again to rewrite existing entries. When `wat` is not on `PATH`, `wat doctor` now suggests putting it there or running `wat install` again to name wat by its path.

## [v0.5.0] - 2026-12-17

### Added

- Release archives include `LICENSE` and `THIRD_PARTY_NOTICES` beside the binary.
- `install.sh` installs a release binary on Linux and macOS without Go. It picks the newest release, or the tag in `WAT_VERSION`, verifies the archive against the release's `sha256sums.txt` and installs `wat` into `WAT_INSTALL_DIR` (default `~/.local/bin`). Windows users download the `.zip` from the release.
- `wat hook --agent <agent> --event <event>` runs the hooks of the modules that `.wat.json` leaves on. A module's hooks are active whenever the module is on, and share the settings of the `hooks` object of the module in `.wat.json`, which `wat init` writes at their defaults; an unknown key or an invalid value there is a configuration error. Both flags are required, and `--agent` is `claude`, `copilot` or `cursor`. An event that no hook of an enabled module handles writes no response, warns on stderr and exits 0. Without `.wat.json` every module is on with its defaults. A hook, decode, merge or encode error exits 1, or with `--fail-closed` the agent runner's deny code (2 for Claude Code and Cursor, 1 for Copilot). An invalid configuration exits 1 before any hook runs, with or without `--fail-closed`. When several hooks answer an event at the same strictness, their reasons reach the agent joined in hook order. A hook that blocks a Stop or SubagentStop on Claude Code or Copilot, or sets a follow-up on Cursor, does not skip the hooks after it: every Stop hook runs and their reasons reach the agent in one answer. Only a hook that stops the agent entirely, or a denied action such as a PreToolUse deny, skips the hooks after it.
- `wat check [module.check | module.* ...]` runs the checks that a repository's `.wat.json` enables, all of them without arguments, and prints each finding as `module.check: where: message`. An argument is a check name such as `files.size`, or `module.*` for every enabled check of a module; a module name alone is an error, and so is an argument that matches no enabled check. Module names, check names and option keys are lowerCamelCase. The top-level keys of the file are module names; a module is on, and so is each of its checks, unless its object sets `"enabled": false`. A check's object may also hold the options that check declares. An unknown module, check or key, or an invalid option value, is an error. Exit code 0 means all selected checks passed. Findings, invalid usage, invalid configuration, and checks that could not run exit 1. Without `.wat.json` every module runs with its defaults.
- The `docs` module: its `links` check reports each relative link in a Markdown file that git tracks, or would track, that points to no file of the repository, as `<file>:<line>: broken link <target>`. Links in code fences, web and `mailto:` links and `#anchors` are not checked; a target starting with `/` is relative to the repository root, and one that leaves the repository is reported.
- The `files` module: its `size` check reports each regular file git tracks that is larger than `maxKib` KiB (default 512), except those matching a glob in `exempt`. A glob without `/` matches a file name at any depth; any other matches the whole path from the repository root, and `**` matches any number of directories. `wat init` writes both options with their defaults.
- The `agentContext` module: its `agentsImport` check reports a `CLAUDE.md` that is missing or has no line that is exactly `@AGENTS.md`. Its `skills` check reads each directory of `.agents/skills`: `SKILL.md` must exist, start with `---` frontmatter whose `name` equals the directory (kebab-case) and whose one-line `description` is at most 1024 characters. `.claude/skills` must be a symlink to `../.agents/skills`, and must not exist without `.agents/skills`. A folded `description: >` is read as `>`, and a checkout without symlink support reports the link as missing.
- The `decisions` module: its `records` check judges the architecture decision records in `dir` (default `docs/decisions`, an option that must be relative and inside the repository). Records are files named `NNNN-title.md`, numbered from 0001 without a gap or a repeat, with a title and the sections of MADR 4.0.0 minimal plus `## Pros and Cons of the Options`, at least two considered options each with a `Good, because` and a `Bad, because` argument, a `Chosen option: "<option>", because <why>` outcome, no unfilled placeholder, no reference to a missing ADR and no reference to source code. A filled-in record kept in another Markdown file is reported. A repository without `dir` passes. The module's hooks guard accepted records, the ones `base` (default `main`) already holds: before an Edit or Write of one, the PreTool hook asks the user, and before an agent or subagent finishes, the Stop hooks block once to have the agent report each such record the branch modified or deleted since `base`. When `base` resolves to no commit, the PreTool hook treats every record on disk as accepted, and the Stop hooks fail. On Cursor, which does not enforce an ask, the PreTool hook only informs; the Stop scan still reports the change. The `hooks` object of the module in `.wat.json` sets `base`, `records` (globs, default `docs/decisions/*.md`; empty switches the guard off) and `cite`.
- The `changelog` module: its `format` check reports where `CHANGELOG.md` departs from Keep a Changelog 1.1.0, as `CHANGELOG.md:<line>: <problem>`: a missing file, a first section that is not `## [Unreleased]`, a release heading that is not `## [X.Y.Z] - YYYY-MM-DD`, a release with no entry or not older than the one above it by SemVer 2.0.0 precedence, and a `###` heading that is not one of the six kinds or repeats within a section. The `versionSource` option is `none` (default), `package-json`, which requires the `version` of `package.json` to equal the newest release, or `git-tags`, which requires a release section for every `vX.Y.Z[-pre]` tag reachable from HEAD. The `vPrefix` option (default `false`) makes release headings `## [vX.Y.Z] - YYYY-MM-DD`, as this changelog writes them.
- The `ciPins` module: its `actions` check reports each `uses:` in `.github/workflows/*.yml` and `*.yaml` that does not end in an exact `@vN.N.N` tag, as `<file>:<line>: <ref> must pin an exact @vN.N.N tag`. Actions in the repository (`./…`) are skipped, `docker://` references are reported, and a repository without workflows passes.
- The `exemptions` module: hooks that ask the user before an agent suppresses or weakens a check. Before an Edit or Write, its PreTool hook asks when the change adds an inline exemption, widens an ignore file, adds a weakening value to a config file, or removes a configured value from one. Before an agent or subagent finishes, its Stop hooks scan what the branch changed since `base` (committed, uncommitted and untracked) and block once for each new finding, asking the agent to report it to the user; a missing `base` branch is an error. Every pattern is a Go regular expression in the `hooks` object of the module in `.wat.json`, whose `config` array lists the files that configure checks. `wat init` writes defaults that protect wat's own `.wat.json` and hook entries. On Cursor, which does not enforce an ask, the PreTool hook only informs; the Stop scan still reports the change.
- The `dependencies` module: a hook that asks the user before an agent adds a dependency. Before a Bash call, its PreTool hook asks when the command, with the redirections that create no file removed, matches a pattern of `commands`. Before an Edit or Write of a `manifest` file, it asks when the change adds a dependency name, read as the keys of the file's `jsonKeys` objects or as the first group of its `line` pattern; a manifest that does not parse gets no opinion. Every pattern is a Go regular expression in the `hooks` object of the module in `.wat.json`, which `wat init` writes empty, so the hook does nothing until a repository fills it in. On Cursor, which does not enforce an ask, the hook only informs, and there is no Stop scan to report the change.

### Changed

- **Breaking:** wat works only in the current directory: `.wat.json` is no longer searched for in parent directories, `WAT_PROJECT_DIR` is no longer read, and `wat init` no longer takes a path. No command requires `.wat.json`: without it every module runs with its defaults. Run wat in the repository root. `wat install` writes Claude Code commands that first run `cd "$CLAUDE_PROJECT_DIR"`, and Copilot entries with `"cwd": "."`.
- **Breaking:** long flags need two dashes: write `--agent`, `--event`, `--fail-closed`, and `--wat-path`, not their single-dash forms. `wat install`, `wat doctor` and `wat version` now reject arguments they used to ignore, with exit 1. Help for `wat` and for each command has a new layout (`wat --help`, `wat <command> --help`, or `-h`), and invalid usage is reported as `wat: error: <problem>` on stderr, without the usage text, and still exits 1.
- **Breaking:** `wat init`, `wat install`, and `wat version` report execution errors on stderr and exit 1. Scripts that match exit 3 should handle exit 1.
- **Breaking:** the root `--version` flag is gone; run `wat version`.
- The errors of `wat hook` and `wat install` for an unknown `--agent` no longer list the accepted names; `--help` still does.
- **Breaking:** a repository is configured by one `.wat.json` at its root, not by the `.wat/` Go module of earlier releases. `wat init` writes `.wat.json` with every module compiled into wat, each check and the settings of the hooks at their defaults, and prints `created .wat.json`; on an existing valid file it keeps the values the file sets, adds what it lacks and prints `updated .wat.json`, and it leaves an invalid file untouched with exit 1. Its `--force` flag is gone. Every module and every check is on until the file sets `"enabled": false` for it, so a repository that wants fewer guards switches them off.
- **Breaking:** `wat install` derives the events to install from the hooks of the enabled modules, without building anything, and writes `wat hook --agent <agent> --event <event>` commands.
- **Breaking:** `wat doctor` is reduced to the module configuration and the installed entries against the expected events (missing, stale, duplicate, invalid commands, wat on `PATH`). It no longer checks the Go toolchain, `go.mod`, compilation or the hook cache, and reports a valid configuration as `.wat.json configuration is valid` instead of counting the enabled modules. A directory without `.wat.json` passes, reported as `no .wat.json in <dir>; the defaults apply`. A report in which nothing failed ends with a passing `install` row, `no install problems`, in place of the row that said no hooks were registered. A failed report exits 4, and failure to determine the working directory exits 1.
- `wat install` always writes the wat path double-quoted in the commands it installs, as `"/usr/bin/wat" hook --agent <agent> --event <event>`. `wat install` and `wat doctor` recognize the `wat hook` entries of an agent config with the flag parser of `wat hook`: its flags in any order and `--fail-closed` are accepted, and any other argument makes the entry invalid. Re-running `wat install` rewrites an entry that carries `--fail-closed` without the flag.
- `wat doctor` reports each agent's hook file under the agent's name (`claude`, `copilot`, `cursor`) instead of `install`, next to that agent's other findings. A hook file that cannot be accessed is no longer also reported as missing, and a missing one is named. An installed command whose `--agent` names another agent fails the check instead of warning.

### Removed

- **Breaking:** `wat help` and `wat help <command>`. Use `wat --help` and `wat <command> --help`.
- **Breaking:** `wat run` is removed; agent configs call `wat hook --agent <agent> --event <event>` (re-run `wat install`).
- **Breaking:** the public SDK packages `sdk/agnostic`, `sdk/claude`, `sdk/copilot`, `sdk/cursor` and `sdk/run` are no longer importable. They are internal to wat and used to write its built-in modules; a Go module that imported them must move its hooks into a module compiled into wat.
- **Breaking:** `wat test` and its `--fixture`, `--expect` and `--verbose` flags are removed, together with the `.wat/testdata` fixtures it used.

### Fixed

- `wat install` keeps every key of an agent config that it does not manage, in its original order. It used to delete them, such as `permissions` and `env` from `.claude/settings.json`.

## [v0.4.0-alpha] - 2026-08-04

### Added

- Copilot typed tool inputs for `glob` / `grep` / `web_search` / `task` / `ask_user` / `update_todo` (`AsGlob`, `AsGrep`, `AsWebSearch`, `AsTask`, `AsAskUser`, `AsUpdateTodo`). Existing Copilot accessors also accept Claude-format and documented alias tool names used on PascalCase `PreToolUse` payloads (for example `Edit`, `Read`, `Write`, `rg`), and normalize Claude / text-editor field aliases (`file_path`, `old_string`, `old_str`, `file_text`, `patch`) onto the Copilot input structs.
- `wat init` writes `.wat/.gitignore` (ignoring `.cache/`) when missing so the hook build cache is not committed by default.
- `wat install` double-quotes the absolute `wat` path in managed hook commands when it contains whitespace or shell metacharacters (`$`, backticks, backslashes, …), escaping those characters so host shells invoke the binary literally (including Windows installs under paths like `Program Files`).

### Changed

- `run.Serve` warns on stderr when no handlers are registered for the selected event (still exit 0).
- **Breaking:** renamed soft-deny builders that were misleadingly named `Ask` to `SoftDeny` (no compatibility alias): `copilot.PermissionRequestResults.SoftDeny`, `cursor.BeforeReadFileResults.SoftDeny`, and `cursor.SubagentStartResults.SoftDeny`. Replace call sites that used `Ask` on those result builders with `SoftDeny`. Real wire-`"ask"` builders (`claude`/`copilot`/`cursor` PreTool / shell / MCP `Ask`, and portable `PreToolResults.Ask`) keep the `Ask` name.

### Fixed

- Copilot tool events with missing snake_case `tool_name` (for example camelCase-only `toolName` / `toolArgs`) return a decode error instead of panicking in `NewInput`.
- Claude PreToolUse multi-handler merge ranks `defer` above `ask` / `allow` (`deny` > `defer` > `ask` > `allow`), matching live host precedence.
- Claude Stop / SubagentStop docs and godoc: `Context` (`additionalContext`) continues the turn; gate it on `StopHookActive` like `FollowUp`.

## [v0.3.0-alpha] - 2026-07-31

### Added

- Claude `UseHooks` registration for previously decode-only events: `Setup`, `InstructionsLoaded` (observe-only), `PostToolBatch`, `TeammateIdle`, `ConfigChange`, `CwdChanged`, `FileChanged`, `WorktreeRemove` (observe-only), `PostCompact` (observe-only), `ElicitationResult`, and `StopFailure` (observe-only). Install/doctor/`run.Inspect` advertise these when handlers are registered.
- Claude `UserPromptExpansion`, `PreCompact`, `PostToolUseFailure`, `PostToolBatch`, and `ConfigChange` expose event-scoped `Block` builders that encode JSON `decision:"block"` with exit 0 (`DecisionOutput`). `TeammateIdle` / `TaskCreated` / `TaskCompleted` `Block` uses Claude exit 2 with stderr feedback (`continue:false` still stops the teammate). Handler errors remain exit 1 (fail-open for most events). See `docs/agents/claude.md`.
- Claude `PermissionRequest` decodes optional `permission_suggestions` and can return `updatedPermissions` on allow via `WithUpdatedPermissions` (same entry shape: add/replace/remove rules, setMode, add/removeDirectories). Echoing a suggestion applies that "always allow" option without prompting.
- Copilot `SubagentStop` decodes `last_assistant_message` (full final subagent response text) and exposes dedicated `SubagentStopResults` / `SubagentStopOutput` with `FollowUp` and `ModifiedResponse` (host field `modifiedResponse`). A block decision wins over a rewrite; rewrites take the last non-empty value across handlers. `AgentStop` remains FollowUp-only. Portable `OnSubagentStop` maps the message onto `Turn.LastAssistantMessage` / `Subagent.Summary` and still exposes only `FollowUp`.
- Copilot `UserPromptTransformed` is registerable via `UseHooks().UserPromptTransformed`. Handlers decode `prompt` / `transformed_prompt` and may rewrite model-facing content with `modified_transformed_prompt` (mutation-only; cannot block).
- Claude `Stop` and `SubagentStop` decode `background_tasks` and `session_crons` (Claude Code v2.1.145+) so handlers can distinguish a finished turn from a pause waiting on background work or session crons. Exported as `BackgroundTask` / `SessionCron` on the Claude SDK; portable stop events do not project these Claude-only inputs.

### Changed

- Copilot `SubagentStop` handlers must migrate from `(context.Context, SubagentStop, StopResults) (StopOutput, error)` to `(context.Context, SubagentStop, SubagentStopResults) (SubagentStopOutput, error)`. `StopResults` / `StopOutput` remain AgentStop-only.
- Claude `UserPromptExpansion` and `PreCompact` handlers now return `DecisionOutput` (was `CommonOutput`) so they can use event-scoped `Block`. `TaskCreated` and `TaskCompleted` handlers now return `ExitBlockOutput` (was `CommonOutput`) for exit-2 `Block`.
- Claude `TaskCreated` / `TaskCompleted` expose flat task fields (`TaskID`, `TaskSubject`, …) instead of a nested `Task` blob. `Elicitation` / `ElicitationResult` use `MCPServerName` (`mcp_server_name`) instead of `ServerName` (`server_name`); `Elicitation` also renames `Schema` to `RequestedSchema`. `StopFailure` uses `Error` / `ErrorDetails` / `LastAssistantMessage` instead of `ErrorType` / `Message`.
- Claude `WorktreeCreate` `Path` encodes as plain stdout for command hooks (the transport wat installs), not JSON `hookSpecificOutput.worktreePath`.

### Fixed

- Copilot `PermissionRequest.Ask` is documented as a soft deny (`behavior:"deny"`, exit 0), not a user-confirmation prompt. Prefer `Deny` to block or `Noop`/nil to fall through to the host permission UI. Cloud agents do not apply `permissionRequest` (use `PreToolUse`); cloud `PreToolUse` ask is treated as deny; command-hook timeouts remain fail-open.
- Claude `TaskCreated` / `TaskCompleted` decode flat `task_id`, `task_subject`, and related task fields instead of a nested `task` blob. `StopFailure` decodes `error`, `error_details`, and `last_assistant_message`. `Elicitation` / `ElicitationResult` use `mcp_server_name` and optional mode/url/id fields. `WorktreeCreate` decodes `name`. `FileChanged` decodes `event`, `ConfigChange` decodes optional `file_path`, and `PostCompact` decodes `compact_summary`.
- Copilot `AgentStop` decodes `stop_hook_active` (including subagent-scoped Stop) so FollowUp handlers can detect an already-forced continuation and avoid runaway loops. Portable `OnStop` / `OnSubagentStop` expose the flag on `Turn.StopHookActive`.
- Claude `WorktreeCreate` encodes `Path` as plain stdout text for command hooks (the transport wat installs). JSON `hookSpecificOutput.worktreePath` was incorrect for that transport and could prevent the host from using the returned directory.

## [v0.2.0-alpha] - 2026-07-27

### Added

- `wat run --agent` / `--event` are forwarded to the hooks binary as dispatch hints: when set, Serve selects dialect/event from the hint (not from detection / `hook_event_name` peek) and may still inspect the payload only to warn on disagreements. Missing `hook_event_name` is allowed when `--event` is present. Mismatches do not fail the run. `wat test` forwards the same flags. `wat doctor` warns when a wat run command’s flags disagree with the native hook config map key or agent file.
- `wat version` (and root `-version` / `--version`) prints the module version string used for `wat init` pinning and the hook build cache key.
- Cursor hook `Envelope` decodes optional common-schema fields `model_id` and `model_params`, using the exported `ModelParam` element type.
- Cursor `afterShellExecution` decodes `sandbox`. Cursor `postToolUseFailure` decodes `is_interrupt`. `afterShellExecution`, `afterMCPExecution`, `postToolUse`, and `postToolUseFailure` prefer documented `duration` via `DurationMillis()` when that field is present (including explicit `0`), falling back to `duration_ms` only when `duration` is absent.
- Cursor `PreToolUse` decodes optional input `agent_message` (pre-call narrative from the agent).
- `sdk/cursor`'s `SubagentStop` event decodes the full native `subagentStop` telemetry payload: `description`, `duration_ms`, `message_count`, `tool_call_count`, and `modified_files`, in addition to the existing identity, status, summary, loop, and transcript fields.
- Cursor `AfterTabFileEdit` decodes Tab-specific edit detail (`range`, `old_line`, `new_line`) via `TabEdit` / `EditRange`, while Agent `AfterFileEdit` continues to use `Edit` with `old_string` / `new_string`.
- Cursor `WorkspaceOpen` handlers can return `pluginPaths` (absolute plugin directories to load for the workspace). This is a desktop/CLI lifecycle hook and does not run in cloud agents.
- `sdk/cursor`'s `PreCompact` event decodes the full native `preCompact` compaction metrics: `context_usage_percent`, `context_tokens`, `context_window_size`, `message_count`, `messages_to_compact`, and `is_first_compaction`, in addition to `trigger`. Observational `user_message` output is unchanged. Portable `OnPreCompact` remains observe-only and does not expose Cursor-only metrics or `user_message`.
- Cursor `AfterAgentThought` decodes optional `duration_ms` for the completed thinking block. The event remains observe-only.
- Cursor `SessionStart` decodes optional `composer_mode` (`"agent"`, `"ask"`, or `"edit"`). The hook is fire-and-forget (the host does not enforce `continue` / `user_message`) and is not available for cloud agents.
- `sdk/cursor`'s `SessionEnd` event decodes the full native `sessionEnd` payload: `duration_ms`, `final_status`, and `error_message`, in addition to the existing `reason` and `is_background_agent` fields. The event remains observe-only.

### Changed

- Cursor `AfterFileEdit`, `AfterShellExecution`, `AfterMCPExecution`, and `PostToolUseFailure` handlers are now observe-only. Existing handlers must migrate from `(context.Context, Event, PostToolResults) (PostToolOutput, error)` to `(context.Context, Event) error`. These events no longer emit host-consumed JSON.
- Cursor `WorkspaceOpen` handlers are now result-producing. Existing `(context.Context, WorkspaceOpen) error` handlers must accept `WorkspaceOpenResults` and return `(WorkspaceOpenOutput, error)`.
- Portable `OnPostTool` still expands to `afterFileEdit` and `afterMCPExecution` for observation (`Context` / `WithUpdatedOutput` are no-ops there), but no longer expands to `afterShellExecution`; use `sdk/cursor.AfterShellExecution` for native auditing. MCP tool output rewrite stays on `postToolUse` (`updated_mcp_tool_output`). Portable `OnPostToolFailure` context is ignored on Cursor; Claude and Copilot still apply it.
- Cursor `PreToolUse` handlers now receive `PreToolUseResults`. `Ask` still encodes `"permission":"ask"` for schema compatibility, but Cursor does not enforce ask for `preToolUse` today; prefer `Allow` or `Deny` when gating is required. Cursor does enforce `"ask"` on `beforeShellExecution` and `beforeMCPExecution`.

### Fixed

- Cursor `BeforeReadFile` `Deny` emits `permission` + `user_message` with exit 0 (no `agent_message` / exit 2), matching Cursor's beforeReadFile schema. `Ask` is coerced to the same deny encoding because the host does not support `"ask"` on this event.
- Cursor `BeforeTabFileRead` `Allow`/`Deny` emit `permission` allow|deny only with exit 0 (no ask, no `user_message` / `agent_message`), matching Cursor's beforeTabFileRead schema.

## [v0.1.1-alpha] - 2026-07-25

### Fixed

- Cursor `SubagentStart` `Deny` emits `permission` + `user_message` with exit 0 (no `agent_message` / exit 2), matching Cursor's subagentStart schema so the host does not re-wrap stdout as the user message.

## [v0.1.0-alpha] - 2026-07-25

### Added

- A `wat` CLI for the complete hook-project lifecycle:
  - `wat init [path]` creates an independent `.wat/` Go module with a minimal portable `OnSessionStart` example, starter `.wat/testdata/` fixtures with expect sidecars, and preserves existing files unless `--force` is explicitly used for `hooks.go`.
  - `wat install` inspects authored registrations and reconciles only the matching wat-managed entries in Claude Code, GitHub Copilot, and Cursor project configuration. Unrelated hooks are preserved and stale wat-managed events are removed.
  - `wat run` builds a content-addressed hook executable on demand, reuses it on warm invocations, and passes the native hook process streams and exit code through. `--fail-closed` maps build failures to exit 2. Hook module path resolution uses the package's owning module so builds work inside a `go.work` workspace that lists multiple modules. The cache key hashes `.wat/` sources except `.cache/` and `testdata/`.
  - `wat test` runs a registered native event against a JSON fixture, including stdin fixtures, and reports the dialect, event, stdout, recognized decision, and exit code. Optional `<fixture>.expect.json` sidecars (or `--expect`) assert exit code, decision, and stdout; a matching expect run exits 0.
  - `wat doctor` checks the Go toolchain, project files, compilation, cache, authored registration manifest, and installed configurations, with actionable fixes and exit 4 when a check fails. Missing install wiring and `wat` not on `PATH` are warnings (hooks will not run until installed). Status labels are colored on a TTY.

- Upward `.wat/` project discovery for CLI commands, with `WAT_PROJECT_DIR` available to select a workspace root explicitly.

- A portable `sdk/agnostic` hook API for Claude Code, GitHub Copilot, and Cursor:
  - typed session start/end, user prompt, pre/post tool, post-tool failure, subagent start/stop, stop, and pre-compact events;
  - fluent `UseHooks().On*` registration that expands to the correct native events for each agent, including Cursor's dedicated shell, MCP, read, and edit hooks;
  - hook-scoped result builders for portable allow/deny/ask, context injection, input/output updates, and stop follow-up behavior;
  - observe-only handlers for events that cannot emit a portable response;
  - normalized event envelopes and tool calls that preserve the native event, native tool name, raw input, call ID, shell command, and MCP identity.

- Canonical typed tool inputs in `sdk/agnostic/tools` for shell, edit, write, read, glob, grep, task, web fetch, and web search operations.

- Native typed hook SDKs for Claude Code, GitHub Copilot, and Cursor, including native event constants and payloads, fluent `UseHooks` registration, hook-scoped response builders, advanced fluent output fields, typed tool inputs, stable decode errors, and native output/exit behavior.

- `sdk/cursor`'s `SubagentStart` event decodes the full native `subagentStart` payload: `parent_conversation_id`, `tool_call_id`, `subagent_model`, `is_parallel_worker`, and `git_branch`, in addition to the existing `subagent_id`, `subagent_type`, and `task`.

- This repository's own `.wat/hooks.go` now includes a real Cursor `subagentStart` hook that denies a subagent spawn pinned to a model other than Cursor's automatic selection.

- `sdk/run` for standalone hook executables and tooling:
  - `Serve` detects one native dialect, decodes a registered event once, invokes handlers in registration order, merges their typed results, stops on a terminal result, and encodes one native response;
  - `Inspect` returns the expanded native dialect/event manifest and handler counts without invoking handlers.

- Deterministic multi-handler composition. Additive fields merge, later replacement fields win with a stderr warning, deny/block and `continue: false` stop later handlers, and nil/zero results remain silent.
