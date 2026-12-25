---
name: conventional-commits
description: Use when committing, or when writing or reviewing a commit message for wat.
---

# Conventional commits

```text
<type>(<optional-scope>): <imperative subject>

<optional body explaining why>
```

The `commit-msg` git hook in `.githooks` checks the form of the subject, its type and the trailing period, once `git config core.hooksPath .githooks` has turned it on. Keep to these:

- Types: `feat` (new user-visible behavior), `fix`, `refactor` (no behavior change), `test`, `docs`, `chore` (build, CI, tooling, dependencies, agent instructions).
- Scope: the area touched, such as `wat`, `run`, `hook`, `claude`, `copilot`, `cursor` or `deps`; leave it out when the change spans several.
- Subject: imperative mood, concise, no trailing period, names the change rather than the files.
- Body: motivation, compatibility or a non-obvious tradeoff. Leave it out when the subject says it all.
- A change that breaks a public CLI contract adds a `BREAKING CHANGE:` footer.

```text
feat(hook): reject an empty commit message
fix(wat): preserve unrelated installed handlers
chore(deps): bump golangci-lint to v2.12.2
```
