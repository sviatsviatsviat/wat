# Run releases through npm from their Git tags

## Context and Problem Statement

wat installs with Go or with its install script, which supports only Linux and macOS and installs one version per user. A repository cannot pin the wat version it runs next to its other development tools, or have an update bot raise it. How should wat run without Go, pinned per repository, without publishing to a package registry?

## Considered Options

* An npm package in the wat repository, installed from a release's Git tag, that downloads that release's binary
* npm packages on npmjs.org, one per platform, as optional dependencies of a wrapper package
* An npm package on the GitHub Packages registry
* The install script only

## Decision Outcome

Chosen option: "An npm package in the wat repository, installed from a release's Git tag, that downloads that release's binary", because it runs through `npx`, `pnpm dlx` or a dev dependency on every platform wat releases for, with no registry, credentials or install scripts.

### Consequences

* Good, because a repository pins wat in its `package.json` and lockfile, and a run needs neither Go nor a global install.
* Good, because Windows users without Go get an install path besides downloading the archive by hand.
* Bad, because a run needs Node 20 or newer, and the first run of each version downloads the binary from GitHub.
* Bad, because every release has to set the package version to its tag; the release workflow refuses a tag that disagrees.
* Bad, because `wat install` must name the binary that runs it rather than the `wat` on `PATH`, which under `npx` is a launcher in a temporary directory. Hooks then name a cached binary of one version, so `wat install` has to run again after the version changes.
* Bad, because it is not yet verified that Dependabot updates a dependency pinned to a Git tag in a pnpm project.

## Pros and Cons of the Options

### An npm package in the wat repository, installed from a release's Git tag, that downloads that release's binary

* Good, because the release archives and `sha256sums.txt` that already exist are all it downloads.
* Good, because the package has no install script, which pnpm would ask the user to approve.
* Bad, because package managers fetch the repository at the tag, and the launcher's version comes from its `package.json` rather than from the tag itself.

### npm packages on npmjs.org, one per platform, as optional dependencies of a wrapper package

* Good, because the package manager downloads only the binary for the machine at install time, and `npx wat` works without a Git reference.
* Bad, because every release publishes six packages to a public registry and needs a publishing token.

### An npm package on the GitHub Packages registry

* Good, because publishing uses the repository's own token.
* Bad, because installing from it needs authentication even for a public package.

### The install script only

* Good, because it adds nothing to maintain.
* Bad, because it cannot pin a version per repository and does not support Windows.
