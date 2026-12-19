# `guard`

Asks the user before an agent suppresses or weakens a check. wat ships no language patterns: the defaults protect only wat's own `.wat.json` and hook entries, and a repository lists its own exemptions, protected files and config files.

## Checks

None.

## Hooks

- PreTool, on an Edit or Write: asks when the change adds an `inline` exemption to a `code` file, changes a `protectedFiles` file in any way, adds a `weakening` value to a `config` file, or removes a value from one.
- PreTool, on a Bash command that runs `git commit`: asks while the work tree holds any such change, judged against `HEAD`: staged, unstaged and untracked files alike. It keeps no record, so a denied commit asks again. A command is a `git commit` when a word of it is `git` and the first word after it that is not an option is `commit`; the words `git commit` inside a quoted argument count too, while a quote stuck to `git`, as in `sh -c "git commit"`, or a command joined to `git` without a space hides it.
- PostTool, after a Bash command: judges the work tree as the Stop scan below does and gives the model each new finding as a message next to the command's result, asking it to report the finding to the user, so a protected file that a shell command changed is reported at once, not at the end of the turn. The message blocks nothing, and the hook keeps a record of its own, so the Stop scan still blocks once for a finding that PostTool reported. A tool other than Bash is not scanned. A tool call that failed sends the agent's failure event, which the module does not handle: a command that fails after it changed a file is reported at Stop. A repository with no commit is an error, as for Stop.
- Stop, SubagentStop: scan the same uncommitted changes against `HEAD` and block once for each new finding, asking the agent to report it to the user. A finding is keyed by its file and the file's content, so a further change to the same file is reported again, and the same content is not. A repository with no commit is an error. A change that is already committed is not reported. The commit gate judges the work tree as it is before its command runs, so a change committed in the same command, or by a tool other than a Bash `git commit`, is reported by none of these hooks.
- On Cursor, which does not enforce an ask on `preToolUse`, the Edit and Write hook only informs; the commit gate runs on `beforeShellExecution`, where Cursor enforces it, and the Stop scan still reports the change.

## Settings

Patterns are Go regular expressions.

| Key | Default | Meaning |
|---|---|---|
| `hooks.cite` | `""` | Text appended to each hook reason, such as the rule it enforces. |
| `hooks.code` | `[]` | Globs of the source files that `inline` applies to. |
| `hooks.inline` | `[]` | Patterns of an inline exemption, such as a `//nolint` directive. |
| `hooks.protectedFiles` | `[]` | Globs of files that an agent may not change without consent, such as `.gitignore`: any change to one asks, and so does a commit while one differs from `HEAD`. |
| `hooks.weakening` | `["\"enabled\"\\s*:\\s*false"]` | Patterns of a value that weakens a check, matched in `config` files. |
| `hooks.skipLists` | `[]` | Patterns of a line that holds a skip list: in a `config` file without `protect`, a value added beside one asks. |
| `hooks.config` | `.wat.json` and the three hook files | The files that configure checks, each with a `glob`, `compare` (`quoted`, the default, compares quoted strings; `lines` compares whole lines) and `protect` (a pattern: only a removed value that matches it asks). |
