# `versions`

Keeps the versions a repository depends on exactly pinned.

## Checks

- `actions`: reports each `uses:` in `.github/workflows/*.yml` and `*.yaml` that does not end in an exact `@vN.N.N` tag, as `<file>:<line>: <ref> must pin an exact @vN.N.N tag`. Actions in the repository (`./…`) are skipped, `docker://` references are reported, and a repository without workflows passes.
- `node`: reads `package.json` and `.node-version` in the repository root, and reports each of the `dependencies` and `devDependencies` that is neither an exact `N.N.N` version nor a `github:<owner>/<repo>#vN.N.N` tag, a `packageManager` that is not `<name>@N.N.N`, a `.node-version` that is not an exact `N.N.N` version, and an `@types/node` in `devDependencies` whose major version is not that of `.node-version`. A missing `.node-version` is reported when `devDependencies` lists `@types/node`; otherwise what is missing is not reported, so a repository without these files passes.

## Hooks

None.

## Settings

None besides the `enabled` switches.
