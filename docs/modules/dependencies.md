# `dependencies`

Asks the user before an agent adds a dependency. wat ships no ecosystem patterns: the hook does nothing until a repository names its commands and manifests.

## Checks

None.

## Hooks

- PreTool, before a Bash call: asks when the command, with the redirections that create no file removed, matches a pattern of `commands`.
- PreTool, before an Edit or Write of a `manifest` file: asks when the change adds a dependency name, read as the keys of the file's `jsonKeys` objects or as the first group of its `line` pattern. A manifest that does not parse gets no opinion.
- On Cursor, which does not enforce an ask, the hook only informs, and there is no Stop scan to report the change.

## Settings

Patterns are Go regular expressions.

| Key | Default | Meaning |
|---|---|---|
| `hooks.commands` | `[]` | Patterns of a shell command that adds a dependency, such as `^pnpm add `. |
| `hooks.manifest` | `[]` | Manifest files, each with a `glob` and either `jsonKeys` (the objects whose keys are dependency names, such as `dependencies` in `package.json`) or `line` (a pattern whose first group is a dependency name). |
| `hooks.cite` | `""` | Text appended to each hook reason, such as the rule it enforces. |
