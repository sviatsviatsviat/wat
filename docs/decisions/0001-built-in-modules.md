# Built-in modules replace hook projects that repositories author

Status: accepted, 2026-12-06.

## Context and Problem Statement

wat lets each repository author its own hook project: a Go program in `.wat/` that registers handlers through the public SDK, which wat builds, caches and runs. This was meant to let anyone write hooks, but it has two costs. A hook is only an entrypoint to the repository's checks: the same checks must run in CI and on a developer's machine, and a hook project outside wat cannot share them with either. And every repository must carry a Go module, a toolchain requirement and a build cache just to enforce a few policies.

How should hooks and checks be delivered so that the same policy runs in the agent, in CI and locally, without every repository writing and building Go?

## Considered Options

* Keep authored hook projects and add a checks API to the SDK.
* Compile modules into wat; a repository's `.wat/` holds only configuration.
* Ship modules as separate executables that wat discovers and runs.

## Decision Outcome

Chosen option: "Compile modules into wat; a repository's `.wat/` holds only configuration", because it is the only option that gives checks and hooks one home without a per-repository build step.

The design:

* A module is a plain Go value compiled into wat: a name, a summary, its checks and, in a later step, its hooks. The list of modules is data, not registration; nothing happens at package initialization.
* A check is a named function that inspects the repository and reports violations as findings. Returning an error means the check could not be performed, which is different from finding a violation. A hook is an entrypoint for one agent event that may run the module's checks.
* A repository enables a module with one TOML file per module, `.wat/<module>.toml`. The file's presence enables the module. Checks are configured as `[checks.<name>]` tables whose only key for now is `enabled`; a check the file does not list is disabled. A module's hooks are active whenever the module is enabled and have no configuration of their own. An unknown module, check or key is an error.
* The commands are `wat init`, `wat install`, `wat hook`, `wat check`, `wat doctor` and `wat version`. `wat check` runs the enabled checks, prints each finding and exits 0 when clean, 1 with findings and 3 when a check could not run. `wat hook` replaces `wat run` and requires `--agent` and `--event`, because the agent's configuration written by `wat install` always supplies them. `wat test`, the `.wat/hooks.go` project, its `go.mod` and the build cache are removed.
* The SDK packages become internal. Their registration machinery existed only to let an external program contribute handlers to a separately built binary, and with modules inside wat it has no user: results become plain data with simple fluent builders, each event package defines its own hook type and its targets, which carry the decoder for the native payload, and install, doctor and dispatch derive events from those targets instead of a separate table.
* Modules prefer portable hooks that map one normalized event onto all three agents; a native hook is for behavior only one agent has. Checks never depend on hook or agent packages, so they run identically in CI.

The change is delivered in steps. Modules and `wat check` come first, additively, so that existing hook projects keep working until the hook path moves into modules and the SDK is made internal.

### Consequences

* Good, because the same check runs from an agent hook, in CI and locally.
* Good, because a repository needs no Go toolchain, module or build cache to use wat; it commits TOML.
* Good, because the registration, merge-across-authors, inspection and code-generation layers go away, along with the public SDK surface to maintain.
* Bad, because repository authors can no longer write arbitrary hooks; a new policy means a change to wat itself.
* Bad, because the public SDK and `wat run`, `wat test` and `.wat/hooks.go` are removed, which breaks existing users.

## Pros and Cons of the Options

### Keep authored hook projects and add a checks API to the SDK

* Good, because authors keep full freedom and nothing breaks.
* Good, because it is the smallest change to wat.
* Bad, because every repository still carries and builds a Go project.
* Bad, because checks live in a program that CI would also have to build, and the registration and manifest layers stay.

### Compile modules into wat; a repository's `.wat/` holds only configuration

* Good, because checks and hooks share one definition and one configuration file.
* Good, because wat is a single binary with no build step at hook time, which also removes a source of latency and failure in the hook path.
* Good, because the config is small, reviewable and validated against the modules wat knows.
* Bad, because policies not shipped in wat cannot be added from a repository.
* Bad, because wat's own release cadence now gates new policies.

### Ship modules as separate executables that wat discovers and runs

* Good, because modules could be written in any language and released independently.
* Bad, because wat would need a protocol, discovery and versioning for modules, which is a larger contract than the one it replaces.
* Bad, because installing wat would no longer be enough to get working checks.
