# `decisions`

Keeps a repository's architecture decision records in one format and guards the accepted ones: those that `base` already holds.

## Checks

- `records`: judges the records in `dir`. Records are files named `NNNN-title.md`, numbered from 0001 without a gap or a repeat, with a title and the sections of MADR 4.0.0 minimal plus `## Pros and Cons of the Options`: at least two considered options, each with a `Good, because` and a `Bad, because` argument, and a `Chosen option: "<option>", because <why>` outcome. A record has no unfilled placeholder, no reference to a missing record and no reference to source code. A filled-in record kept in another Markdown file is reported. A repository with no records anywhere passes.

## Hooks

- PreTool: asks the user before an Edit or Write of an accepted record. When `base` resolves to no commit, every record on disk counts as accepted.
- Stop, SubagentStop: block once to have the agent report each accepted record the branch modified or deleted since `base`. They fail when `base` resolves to no commit.
- On Cursor, which does not enforce an ask, the PreTool hook only informs; the Stop scan still reports the change.

## Settings

| Key | Default | Meaning |
|---|---|---|
| `records.dir` | `docs/decisions` | The directory of the records, relative and inside the repository. |
| `hooks.base` | `main` | The branch whose records count as accepted. |
| `hooks.records` | `["docs/decisions/*.md"]` | Globs of the files the hooks guard; empty switches them off. |
| `hooks.cite` | `""` | Text appended to each hook reason, such as the rule it enforces. |
