---
name: changelog
description: Maintain CHANGELOG.md and cut wat releases. Use when a change alters what a user of the CLI can observe, when editing the [Unreleased] section, or when releasing a version.
---

# Changelog

`CHANGELOG.md` follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions by [Semantic Versioning](https://semver.org/). Its users run the CLI; the Go packages are internal. Match the style of the entries already there.

Add the entry under `## [Unreleased]` in the same change as the behavior.

## What gets an entry

A new or changed behavior a user can observe:

- a CLI command, flag, discovery rule, installed config, cache rule, report, output stream or exit code;
- a compatibility contract users rely on, such as the hook output an agent receives;
- a native protocol mapping or the output a hook returns to an agent;
- a security property.

No entry for internal refactors, tests, CI, lint configuration, documentation-only work, or the agent instructions and skills of this repository. A change with no observable behavior leaves the changelog untouched.

## Writing an entry

- Write the outcome, not the implementation: what the user can do or rely on. Internal packages, codec files and helpers are never named.
- One bullet per feature, with its related details.
- The kinds are `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed` and `Security`, each a `###` heading used once per release.
- Start the bullet of a breaking change with `**Breaking:**` and say what the user must change.
- Use `Changed`, `Removed` and `Fixed` only for behavior a tagged release has shipped; behavior new since the last release is `Added`, however often it changed on `main`.

## Releasing

Only when the user asks for a release. Releases are git tags; the Go module and the CLI version come from the tag, and `proxy.golang.org` serves the module once it is pushed.

1. In one pull request: rename `## [Unreleased]` to `## [vX.Y.Z] - YYYY-MM-DD` (with the `v`; a pre-release such as `v0.5.0-alpha` is fine), add a new empty `## [Unreleased]` above it, set `version` in `package.json` to the tag without the `v`, and move the install pins and version examples to the new tag (`rg` the previous tag).
2. After it is merged, the user tags that commit of `main`: `git tag -a vX.Y.Z -m vX.Y.Z && git push origin vX.Y.Z`.
3. The release workflow refuses a tag whose commit is not on `main` or whose `package.json` has another version, publishes the GitHub Release with that section as its notes and attaches the binaries and `sha256sums.txt`; a `vX.Y.Z-…` tag is a prerelease. It then runs the tag through `npx` on Linux, macOS and Windows. Do not write the notes by hand. `bash .github/scripts/changelog-section.sh vX.Y.Z` shows them locally.
4. Check the release: `go list -m github.com/sviatsviatsviat/wat@vX.Y.Z`.
