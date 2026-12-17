# `files`

Keeps the files a repository tracks small: a large file stays in git history after it is deleted.

## Checks

- `size`: reports each regular file git tracks that is larger than `maxKib` KiB, except those matching a glob in `exempt`.

## Hooks

None.

## Settings

| Key | Default | Meaning |
|---|---|---|
| `size.maxKib` | `512` | The largest size a tracked file may have, in KiB. |
| `size.exempt` | `[]` | Globs of files the check skips. A glob without `/` matches a file name at any depth; any other matches the whole path from the repository root, and `**` matches any number of directories. |
