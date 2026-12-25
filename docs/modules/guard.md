# `guard`

Warns when a branch suppresses or weakens a check. wat ships no language patterns: the defaults cover only `.wat.json`, and a repository lists its own exemptions, protected files and config files.

## Checks

- `exemptions`: judges each file that the branch changed since its [base](../../README.md#the-base-of-a-branch) and warns of the first of these it finds in the file:
  - an `inline` exemption added to a `code` file, one beside an exemption that was already there included; an exemption that only moved is not reported;
  - any change to a `protectedFiles` file, one added or deleted included;
  - a `weakening` value added to a `config` file, or a value that the file no longer holds;
  - a value added near a skip list of a `config` file.

A warning fails nothing: whether the exemption is justified is for the reviewer of the pull request to judge.

## Hooks

None.

## Settings

Patterns are Go regular expressions.

| Key | Default | Meaning |
|---|---|---|
| `exemptions.cite` | `""` | Text appended to each warning, such as the rule it rests on. |
| `exemptions.code` | `[]` | Globs of the source files that `inline` applies to. |
| `exemptions.inline` | `[]` | Patterns of an inline exemption, such as a `//nolint` directive. |
| `exemptions.protectedFiles` | `[]` | Globs of files whose every change is reported, such as `.gitignore`. |
| `exemptions.weakening` | `["\"enabled\"\\s*:\\s*false"]` | Patterns of a value that weakens a check, matched in `config` files. |
| `exemptions.skipLists` | `[]` | Patterns of a line that holds a skip list: in a `config` file without `protect`, a value added beside one is reported. |
| `exemptions.config` | `.wat.json`, by lines | The files that configure checks, each with a `glob`, `compare` (`quoted`, the default, compares quoted strings; `lines` compares whole lines) and `protect` (a pattern: only a removed value that matches it is reported). |
