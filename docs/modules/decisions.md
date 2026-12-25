# `decisions`

Keeps a repository's architecture decision records in one format and warns when a branch changes an accepted one: a record that the [base](../../README.md#the-base-of-a-branch) of the branch already holds.

## Checks

- `records`: judges the records in `dir`. Records are files named `NNNN-title.md`, numbered from 0001 without a gap or a repeat, with a title and the sections of MADR 4.0.0 minimal plus `## Pros and Cons of the Options`: at least two considered options, each with a `Good, because` and a `Bad, because` argument, and a `Chosen option: "<option>", because <why>` outcome. A record has no unfilled placeholder, no reference to a missing record and no reference to source code. A filled-in record kept in another Markdown file is reported. A repository with no records anywhere passes.
- `accepted`: warns of each accepted record that the branch changed or deleted. A record that the branch adds is a draft and is not reported.

## Hooks

None.

## Settings

| Key | Default | Meaning |
|---|---|---|
| `records.dir` | `docs/decisions` | The directory of the records, relative and inside the repository. |
| `accepted.records` | `["docs/decisions/*.md"]` | Globs of the files that the check judges; empty reports nothing. |
| `accepted.cite` | `""` | Text appended to each warning, such as the rule it rests on. |
