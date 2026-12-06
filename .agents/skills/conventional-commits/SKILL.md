---
name: conventional-commits
description: Use when committing, or when writing or reviewing a commit message for wat.
---

# Conventional commits

```text
<type>(<optional-scope>): <imperative subject>

<optional body explaining why>
```

No hook checks the message yet, so keep to these:

- Types: `feat` (new user-visible behavior), `fix`, `refactor` (no behavior change), `test`, `docs`, `chore` (build, CI, tooling, dependencies, agent instructions).
- Scope: the area touched, such as `wat`, `run`, `agnostic`, `claude`, `copilot`, `cursor` or `deps`; leave it out when the change spans several.
- Subject: imperative mood, concise, no trailing period, names the change rather than the files.
- Body: motivation, compatibility or a non-obvious tradeoff. Leave it out when the subject says it all.
- A change that breaks a public SDK or CLI contract adds a `BREAKING CHANGE:` footer.

```text
feat(agnostic): add portable pre-compact hook
fix(wat): preserve unrelated installed handlers
chore(deps): bump golangci-lint to v2.12.2
```
