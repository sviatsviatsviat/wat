---
name: release
description: Cut a wat release. Use only when the user asks to release a version of wat.
---

# Releasing wat

Releases are git tags that follow [Semantic Versioning](https://semver.org/); the Go module and the CLI version come from the tag, and `proxy.golang.org` serves the module once it is pushed.

1. In one pull request: run `changelog release vX.Y.Z` (with the `v`; a pre-release such as `v0.5.0-alpha` is fine), which turns `## [Unreleased]` of `CHANGELOG.md` into that release, dated today, and move the install pins and version examples to the new tag (`rg` the previous tag).
2. After it is merged, the user tags that commit of `main`: `git tag -a vX.Y.Z -m vX.Y.Z && git push origin vX.Y.Z`.
3. The release workflow refuses a tag whose commit is not on `main`, publishes the GitHub Release with that section as its notes and attaches the binaries and `sha256sums.txt`; a `vX.Y.Z-…` tag is a prerelease. Do not write the notes by hand. `changelog show vX.Y.Z --raw` shows them locally.
4. Check the release: `go list -m github.com/sviatsviatsviat/wat@vX.Y.Z`.
