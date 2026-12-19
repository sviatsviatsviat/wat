# `exemptions`

Asks the user before an agent suppresses or weakens a check. wat ships no language patterns: the defaults protect only wat's own `.wat.json` and hook entries, and a repository lists its own exemptions, protected files and config files.

## Checks

None.

## Hooks

- PreTool: before an Edit or Write, asks when the change adds an `inline` exemption to a `code` file, changes a `protectedFiles` file in any way, adds a `weakening` value to a `config` file, or removes a value from one.
- Stop, SubagentStop: scan what the branch changed since `base`, committed, uncommitted and untracked, and block once for each new finding, asking the agent to report it to the user. A missing `base` branch is an error.
- The finding for a `protectedFiles` file names the lines the change added and removed, as `a change to .gitignore, a protected file: +"build", -"out"`: at most five of each, then `+N more` or `-N more`. A different change to the file is a new finding, unless it differs only past those lines or in their order.
- On Cursor, which does not enforce an ask, the PreTool hook only informs; the Stop scan still reports the change.

## Settings

Patterns are Go regular expressions.

| Key | Default | Meaning |
|---|---|---|
| `hooks.base` | `main` | The branch the Stop scan compares with. |
| `hooks.cite` | `""` | Text appended to each hook reason, such as the rule it enforces. |
| `hooks.code` | `[]` | Globs of the source files that `inline` applies to. |
| `hooks.inline` | `[]` | Patterns of an inline exemption, such as a `//nolint` directive. |
| `hooks.protectedFiles` | `[]` | Globs of files that an agent may not change without consent, such as `.gitignore`: any change to one asks. |
| `hooks.weakening` | `["\"enabled\"\\s*:\\s*false"]` | Patterns of a value that weakens a check, matched in `config` files. |
| `hooks.skipLists` | `[]` | Patterns of a line that holds a skip list: in a `config` file without `protect`, a value added beside one asks. |
| `hooks.config` | `.wat.json` and the three hook files | The files that configure checks, each with a `glob`, `compare` (`quoted`, the default, compares quoted strings; `lines` compares whole lines) and `protect` (a pattern: only a removed value that matches it asks). |
