# `changelog`

Keeps a repository's `CHANGELOG.md` in the Keep a Changelog 1.1.0 format.

## Checks

- `format`: reports where `CHANGELOG.md` departs from Keep a Changelog 1.1.0: a missing file, a first section that is not `## [Unreleased]`, a release heading that is not `## [X.Y.Z] - YYYY-MM-DD`, a release with no entry or not older than the one above it by SemVer 2.0.0 precedence, and a `###` heading that is not one of the six kinds or repeats within a section.

## Hooks

None.

## Settings

| Key | Default | Meaning |
|---|---|---|
| `format.versionSource` | `none` | `package-json` also requires the `version` of `package.json` to equal the newest release; `git-tags` requires a release section for every `vX.Y.Z[-pre]` tag reachable from HEAD. |
| `format.vPrefix` | `false` | Release headings are `## [vX.Y.Z] - YYYY-MM-DD`. |
