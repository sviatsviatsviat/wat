# Architecture

`wat` separates native hook protocols, portable policy, process dispatch, and CLI orchestration. The central design rule is that protocol-specific behavior stays in its agent package. `internal/hookapis/portable` defines the portable model and how to adopt it, each agent's `portable` subpackage adapts that agent to the model.

## Dependency direction

```text
cmd/wat                         (the composition root)
  -> cmd/wat/internal/*
  -> internal/modules/<module>, internal/hookapis/<agent>/portable  (each registered by its Register)
  -> internal/**                (nothing in internal imports cmd)
  -> the standard library       (and Kong, in cmd/wat only)

cmd/wat/internal/config
  -> internal/settings            (config is the settings.Config that the modules merge their settings from)

cmd/wat/internal/dispatch, cmd/wat/internal/doctor, cmd/wat/internal/installcfg
  -> internal/hookapis/common

internal/modules
  -> internal/checksapi
  -> internal/hookapis/common
  -> internal/settings            (the Config that Registry.Module binds each module's settings from)

internal/modules/<module>
  -> internal/modules             (the Registry and the Module its Register adds checks and hooks to)
  -> internal/checksapi
  -> internal/settings            (Switch, and the rules of its settings)
  -> internal/hookapis/common, internal/hookapis/portable/<event>
  -> internal/modules/internal/*  (what modules share: git and the guards' consent code)

internal/checksapi
  -> (no hookapis package)

internal/settings
  -> the standard library       (nothing else in the repository)

internal/hookapis/common
  -> the standard library

internal/hookapis/portable      (and its event packages)
  -> internal/hookapis/common

internal/hookapis/{claude,copilot,cursor}
  -> internal/hookapis/common
  -> internal/hookapis/portable (an agent's portable subpackage adapts it; the native packages do not)
```

`internal/hookapis` holds the packages that define hooks: `common`, the shared base; `portable`, the normalized model; and one package per agent. Every package in it may import `common`. Only `claude`, `copilot` and `cursor` may import `portable`; any other import between two of them is forbidden. `common` imports no other package of the repository.

The only third-party runtime dependency is [Kong](decisions/0001-parse-the-command-line-with-kong.md), imported by the command package `cmd/wat` alone. The nested module `tools/lint` requires the two packages its lint plugin needs and ships nothing. Apart from Kong, `cmd/wat` and its packages import only `internal` and the standard library. Portable defines the model and how to adopt it, and imports no agent; each agent owns its adapter in its `portable` subpackage.

## Package responsibilities

### `cmd/wat`

The command root owns argument parsing, help text, and process exit codes, and it is the composition root: it creates the agents' `common.Registry` and the `modules.Registry`, and calls the `Register` of each agent and module it compiles in, passing each module the `settings.Config` that it merges its settings from. It knows no agent's protocol and no module's settings. Behavior lives in focused `cmd/wat/internal` packages, each described by its own package documentation, with filesystem, environment, process, and I/O dependencies injected so it can be tested without mutating the developer's machine. The root reads the project's `.wat.json` once, before it parses the command line, registers the modules with it and validates what they merged; a missing file reads as an empty object, so every module has its defaults. `init` does the same for the directory of its path argument. The root supplies checks to checkrun and hooks to dispatch, install and doctor, and a load error to each, which only a command that needs the project reports. For init the root encodes the effective configuration that the modules merged and supplies it directly to initproj.

### `e2e`

The [`e2e`](../e2e/) package owns public end-to-end coverage.

### `cmd/wat/internal/dispatch`

`dispatch` is the process boundary of `wat hook`: for one agent and native event it selects the hooks of the enabled modules that target it, in module and hook order, decodes the payload once, invokes each hook with the repository's `common.Env`, folds the outputs and encodes once. The package documentation describes the cycle and the merge order. The same `common.Target` lists that it selects by are what `wat install` and `wat doctor` derive from their supplied hooks, so which events are installed is never maintained in a separate CLI table.

### Per-agent packages

`internal/hookapis/claude`, `internal/hookapis/copilot`, and `internal/hookapis/cursor` own the native wire contracts of the events wat handles:

- event-name and dialect constants;
- typed event payloads, with the fields wat reads, and embedded native envelopes;
- typed result builders and outputs;
- output merge, stop, encode, and exit behavior;
- decode errors that name the agent.

Wire fields and native concepts shared by several events stay in the owning agent. Each agent's protocol can evolve independently.

### `internal/hookapis/portable`

Portable owns the normalized hook model and how compiled-in modules adopt it. Each agent's adapter owns the mapping between portable events and its native protocol, and its `Register` adds the agent's manifest to the `common.Registry` that the composition root creates. The `modules.Registry` resolves a module's portable hooks to native targets with that registry when the module registers, before validation, installation, or dispatch.

Canonical tool names and typed portable inputs live in `internal/hookapis/portable/tools`. Native names are always preserved on `ToolCall.Native`; normalization must not discard protocol information.

Portable APIs expose only behavior that all three agents can represent honestly. Agent-specific behavior, such as Cursor's exit code for a denied permission, remains in the native agent packages.

### `internal/settings`

`internal/settings` is the contract between a module and the configuration: a module owns one settings struct, whose json tags are the keys of its object in `.wat.json`, with its defaults and validation, so the loader knows no field. The struct holds the module's `enabled`, one nested struct per check, with its own `enabled` and the check's settings, and the settings of its hooks. A module passes its defaults to `Registry.Module`, which has the `Config` that the composition root gave the registry merge the file over them. `go doc ./internal/settings` describes the settings structs and the rules.

### `internal/modules` and `internal/checksapi`

Each module merges its settings during registration and adds its individual checks and hooks in execution order, through the handle that applies the module's switch. The registry keeps only the checks whose module and object leave them enabled, so to `wat check` a disabled check does not exist, and a module that is off adds no hooks. A check can report violations while completing successfully. An execution error means the check could not finish.

### `internal/hookapis/common`

`common` is the protocol machinery the native agent packages share, and the hook contracts (`Hook`, `Env`, `Group`, `Manifest`, and the `Registry` of the agents' manifests) that modules, agents and portable all use. Package roots of the agents should expose typed concepts, not general-purpose `common` helpers merely for convenience.

## Architectural invariants

- Inside `internal/hookapis`, every package may import `common`, only `claude`, `copilot` and `cursor` may import `portable`, and no other package imports another. `depguard` in `.golangci.yml` enforces this.
- Nothing under `internal` imports `cmd`; apart from the dependency below, `cmd/wat` imports only `internal` and the standard library.
- Native wire encoding stays inside the owning agent package.
- `wat install` and `wat doctor` derive native events from the `Targets` of the enabled modules' hooks; the CLI keeps no event table of its own.
- The only third-party runtime dependency is Kong, which only the command package `cmd/wat` imports.
- `internal/checksapi` imports no `internal/hookapis` package, so checks run the same in CI.
- Portable APIs expose only behavior all three agents can represent.
- An exported name has a use in non-test code, and an exported func, const or var has one in another package, which `deadexport` in `scripts/check.sh` enforces.
- Package initialization has no external side effects, and nothing registers itself: the composition root calls each agent's and module's `Register`.
- A check or hook gets its settings only as a typed value its module got from `Registry.Module`; `common.Env` carries no settings.
- Merge helpers do not mutate caller-owned maps or slices.
