# `commits`

Keeps commit messages in the [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) format.

## Checks

- `message`: reports a commit message whose subject is not `<type>: <subject>` or `<type>(<scope>): <subject>`, with an optional `!` before the colon, that has an unknown type or scope, or that ends with a period. The types are `feat`, `fix`, `refactor`, `test`, `docs` and `chore`. The subject is the first line that is neither blank nor a `#` comment; the rest of the message is not checked.

The check reads the message from standard input, so it runs only when an argument of `wat check` selects it, as a git `commit-msg` hook does. `wat install` does not write that hook. Keep it in the repository as an executable `.githooks/commit-msg`, and turn it on once per clone with `git config core.hooksPath .githooks`:

```sh
#!/bin/sh
exec wat check commits.message <"$1"
```

Git also runs the hook for merge commits, so a generated subject such as `Merge branch 'topic'` is reported.

## Hooks

None.

## Settings

| Key | Default | Meaning |
|---|---|---|
| `message.scopes` | `[]` | The scopes a subject may have; empty allows any. A subject without a scope always passes. |
