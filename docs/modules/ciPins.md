# `ciPins`

Keeps what CI runs exactly pinned.

## Checks

- `actions`: reports each `uses:` in `.github/workflows/*.yml` and `*.yaml` that does not end in an exact `@vN.N.N` tag, as `<file>:<line>: <ref> must pin an exact @vN.N.N tag`. Actions in the repository (`./…`) are skipped, `docker://` references are reported, and a repository without workflows passes.

## Hooks

None.

## Settings

None besides the `enabled` switches.
