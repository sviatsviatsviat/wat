# `dependencies`

Warns when a branch adds a dependency. wat ships no ecosystem patterns: the check reports nothing until a repository names its manifests.

## Checks

- `added`: warns of each dependency name that a `manifest` file holds and did not hold at the [base](../../README.md#the-base-of-a-branch) of the branch, read as the keys of the file's `jsonKeys` objects or as the first group of its `line` pattern. A changed version is not reported. A manifest that does not parse as JSON fails the check; when only the one at the base does not, every name counts as added.

## Hooks

None.

## Settings

Patterns are Go regular expressions.

| Key | Default | Meaning |
|---|---|---|
| `added.manifest` | `[]` | Manifest files, each with a `glob` and either `jsonKeys` (the objects whose keys are dependency names, such as `dependencies` in `package.json`) or `line` (a pattern whose first group is a dependency name). |
| `added.cite` | `""` | Text appended to each warning, such as the rule it rests on. |
