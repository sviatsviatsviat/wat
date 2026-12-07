# Repository-specific lint rules are a golangci-lint module plugin in a nested module

## Context and Problem Statement

wat wants a lint rule that no linter in golangci-lint provides: a struct type with methods is declared with them in a file named after the type, and that file holds no other type. The rule has to fail the same check that runs lint today, in the Dev Container and in CI, and it has to come with a command that repairs existing violations, because hundreds of declarations break it. How is a rule written for this repository run, without adding a dependency to the module that ships the CLI?

## Considered Options

* A golangci-lint module plugin, built into a custom golangci-lint binary, in a nested Go module
* A standalone analyzer command, run beside golangci-lint
* A built-in wat module
* The convention alone, enforced in review

## Decision Outcome

Chosen option: "A golangci-lint module plugin, built into a custom golangci-lint binary, in a nested Go module", because it is the only option that reports the rule through the one lint run, with its configuration and its output, and keeps the dependencies it needs out of the module that ships the CLI.

The plugin and the repair command live in the nested module `tools/lint`, whose `go.mod` requires `golang.org/x/tools` and the golangci-lint plugin registration package and nothing else. The user accepted those two dependencies by choosing this option. The root `go.mod` gains no requirement. The pinned golangci-lint builds the custom binary with its `custom` command, which clones golangci-lint at the pinned version and builds it with the plugin from a file at the repository root that names the plugin and the version, as the [golangci-lint module plugin documentation](https://golangci-lint.run/plugins/module-plugins/) describes. The check script builds the binary when it is missing or when that file or the plugin changed, and runs lint, vet, tests and the dead-code check for the nested module as well.

### Consequences

* Good, because the rule is reported and configured like any other linter of the lint run.
* Good, because the nested module keeps the analysis dependency out of the CLI's module, so its dependency list and the shipped binary do not change.
* Good, because the repair command shares its detection with the plugin, so a repair and a report cannot disagree.
* Bad, because the first lint run on a machine clones golangci-lint at the pinned version and compiles it, which needs git and network access and takes longer than installing a release binary.
* Bad, because the plugin follows the pinned golangci-lint and the analysis library it uses; bumping golangci-lint can require bumping the plugin's dependency with it.
* Bad, because plain `golangci-lint run` fails on this repository's configuration, which names a linter only the custom binary has; editors and tools must run the custom binary instead.
* Bad, because the nested module has its own `go.mod`, so the check script has to run the Go checks for it separately.

## Pros and Cons of the Options

### A golangci-lint module plugin, built into a custom golangci-lint binary, in a nested Go module

* Good, because it adds the rule to the existing lint run and configuration.
* Good, because the [module plugin interface](https://golangci-lint.run/plugins/module-plugins/) is the documented way to add a linter to golangci-lint v2.
* Bad, because lint needs a build step before it runs.

### A standalone analyzer command, run beside golangci-lint

* Good, because it needs no custom golangci-lint build.
* Bad, because it is a second lint invocation with its own output format and its own place in the check script and CI.
* Bad, because editors that show golangci-lint diagnostics would not show it.

### A built-in wat module

* Good, because wat already ships repository checks and runs them with `wat check`.
* Bad, because the rule is about Go source and needs the Go syntax tree, which would put the analysis dependency in the module that ships the CLI or force a hand-written parser, for a rule that no wat user asked for.

### The convention alone, enforced in review

* Good, because it costs nothing to build.
* Bad, because nothing fails when the convention is broken, and the existing violations show it drifts.
