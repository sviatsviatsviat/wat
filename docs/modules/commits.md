# `commits`

Keeps commit messages in the [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) format.

## Checks

None.

## Hooks

- git's `commit-msg`: rejects a commit whose subject is not `<type>: <subject>` or `<type>(<scope>): <subject>`, with an optional `!` before the colon, that has an unknown type or scope, or that ends with a period. The types are `feat`, `fix`, `refactor`, `test`, `docs` and `chore`. The subject is the first line that is neither blank nor a `#` comment; the rest of the message is not checked.

`wat install` does not install this hook. Keep it in the repository as an executable `.githooks/commit-msg`, and turn it on once per clone with `git config core.hooksPath .githooks`:

```sh
#!/bin/sh
exec wat hook --agent git --event commit-msg <"$1"
```

With the module off, `wat hook` only warns and the commit passes. Git also runs the hook for merge commits, so a generated subject such as `Merge branch 'topic'` is rejected.

## Settings

| Key | Default | Meaning |
|---|---|---|
| `hooks.scopes` | `[]` | The scopes a subject may have; empty allows any. A subject without a scope always passes. |
