# Architecture

`wat` separates native hook protocols, portable policy, process dispatch, and CLI orchestration. The central design rule is that protocol-specific behavior stays in its agent package. `internal/hookapis/portable` defines the portable model and how to adopt it, each agent's `portable` subpackage adapts that agent to the model.

## Dependency direction

```text
cmd/wat                         (the composition root)
  -> cmd/wat/internal/*
  -> internal/modules/<module>, internal/hookapis/<agent>/portable  (each registered by its Register)
  -> internal/**                (nothing in internal imports cmd)
  -> the standard library       (and Kong, in cmd/wat only, and the TOML parser, in cmd/wat/internal/config only)

cmd/wat/internal/config, cmd/wat/internal/initproj
  -> internal/setting             (each implements a setting.Store: config reads the files, initproj records the defaults)

cmd/wat/internal/dispatch, cmd/wat/internal/doctor, cmd/wat/internal/installcfg
  -> cmd/wat/internal/config
  -> internal/modules, internal/hookapis/common

internal/modules
  -> internal/checksapi
  -> internal/setting
  -> internal/hookapis/common

internal/modules/<module>
  -> internal/modules             (the Registry its Register adds checks and hooks to)
  -> internal/checksapi
  -> internal/setting             (the settings a check or the module's hooks bind)
  -> internal/hookapis/common, internal/hookapis/portable/<event>
  -> internal/modules/internal/*  (what modules share: git and the guards' consent code)

internal/checksapi
  -> internal/setting
  -> (no hookapis package)

internal/setting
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

The third-party runtime dependencies are the TOML parser, imported by `cmd/wat/internal/config` alone, and [Kong](decisions/0001-parse-the-command-line-with-kong.md), imported by the command package `cmd/wat` alone. The nested module `tools/lint` requires the two packages its lint plugin needs and ships nothing. Apart from those two, `cmd/wat` and its packages import only `internal` and the standard library. Portable defines the model and how to adopt it, and imports no agent; each agent owns its adapter in its `portable` subpackage.

## Package responsibilities

### `cmd/wat`

The command root owns argument parsing, help text, and process exit codes, and it is the composition root: it creates the agents' `common.Registry` and the `modules.Registry`, and calls the `Register` of each agent and module it compiles in, the `modules.Registry` carrying the `setting.Store` that the modules bind their settings from ([ADR-0002](decisions/0002-inject-settings-agents-and-modules-from-the-composition-root.md)). It knows no agent's protocol and no module's settings. Behavior lives in focused `cmd/wat/internal` packages, each described by its own package documentation, with filesystem, environment, process, and I/O dependencies injected so it can be tested without mutating the developer's machine. `config` loads `.wat/*.toml`, registers the modules with a `setting.Store` of those files, validates each file against what its module asked for and bound, and yields the checks and hooks of the enabled modules; `hookcmd` (`wat hook`), `checkrun` (`wat check`), `installcfg` (`wat install`) and `doctor` work from that configuration, and `initproj` (`wat init`) from a Store that enables every module and builds each module's file from what the module contributes; `hostconfig` and `paths` describe the agents' native config files.

### `e2e`

The [`e2e`](../e2e/) package owns public end-to-end coverage.

### `cmd/wat/internal/dispatch`

`dispatch` is the process boundary of `wat hook`: for one agent and native event it selects the hooks of the enabled modules that target it, in module and hook order, decodes the payload once, invokes each hook with the repository's `common.Env`, folds the outputs and encodes once. The package documentation describes the cycle and the merge order. The same `common.Target` lists that it selects by are what `wat install` and `wat doctor` read through `config.Config`, so which events are installed is never maintained in a separate CLI table.

### Per-agent packages

`internal/hookapis/claude`, `internal/hookapis/copilot`, and `internal/hookapis/cursor` own the native wire contracts of the events wat handles:

- event-name and dialect constants;
- typed event payloads, with the fields wat reads, and embedded native envelopes;
- typed result builders and sealed outputs;
- output merge, stop, encode, and exit behavior;
- decode errors that name the agent.

Wire fields and native concepts shared by several events stay in the owning agent. Each agent's protocol can evolve independently.

### `internal/hookapis/portable`

Portable owns the normalized hook model and how compiled-in modules adopt it. Each agent's adapter owns the mapping between portable events and its native protocol, and its `Register` adds the agent's manifest to the `common.Registry` that the composition root creates. The `modules.Registry` resolves a module's portable hooks to native targets with that registry when the module registers, before validation, installation, or dispatch.

Canonical tool names and typed portable inputs live in `internal/hookapis/portable/tools`. Native names are always preserved on `ToolCall.Native`; normalization must not discard protocol information.

Portable APIs expose only behavior that all three agents can represent honestly. Agent-specific behavior, such as Cursor's exit code for a denied permission, remains in the native agent packages.

### `internal/setting`

`internal/setting` is the contract between a settings struct and the configuration: a check, or a module for its hooks, owns the mapping of its struct to its TOML table through the struct's `Bind`, so the loader knows no field, and only `cmd/wat/internal/config` converts between TOML text and the package's `Table` and `Doc`. A module binds its tables through the `Source` of its file, which the composition root's `Store` supplies, while it builds its checks and hooks, and hands them the bound values. `go doc ./internal/setting` describes the bindings and modes.

### `internal/modules` and `internal/checksapi`

`internal/modules` owns the `Registry` that the checks and hooks of the modules are collected in; it holds no module. Each module's checks and hooks live in its own package, `internal/modules/<module>`, whose `Register` calls `Registry.Module`, which scopes the Registry's settings store to the module's file, registers nothing for a module the repository has not enabled, and otherwise records the module's config header in its `setting.Source` and hands the Source to a function that adds each check and hook; `AddHook` adopts the portable hooks. A check takes its qualified name (`files/size`) and whether the repository enabled it from the Source, declares itself and its summary to it, and does nothing when it is not enabled; a hook names its module, from the module's own constant, in its errors. Consumers see only the checks and the hooks, and `wat init` writes the files that the modules built through its Store. `internal/checksapi` defines checks, findings and the `Repo` a check inspects; a check is made by `checksapi.New` or `checksapi.Plain` from the module's `setting.Source`, with its settings type for `New`, and a module's hooks get the settings its `Register` binds with `Source.Hooks`, so neither casts its settings. A check can report violations while completing successfully. An execution error means the check could not finish.

### `internal/hookapis/common`

`common` is the protocol machinery the native agent packages share, and the hook contracts (`Hook`, `Env`, `Group`, `Manifest`, and the `Registry` of the agents' manifests) that modules, agents and portable all use. Package roots of the agents should expose typed concepts, not general-purpose `common` helpers merely for convenience.

## Architectural invariants

- Inside `internal/hookapis`, every package may import `common`, only `claude`, `copilot` and `cursor` may import `portable`, and no other package imports another. `depguard` in `.golangci.yml` enforces this.
- Nothing under `internal` imports `cmd`; apart from the two dependencies below, `cmd/wat` imports only `internal` and the standard library.
- Native wire encoding stays inside the owning agent package.
- `wat install` and `wat doctor` derive native events from the `Targets` of the enabled modules' hooks; the CLI keeps no event table of its own.
- The only third-party runtime dependencies are the TOML parser, which only `cmd/wat/internal/config` imports, and Kong, which only the command package `cmd/wat` imports.
- `internal/checksapi` imports no `internal/hookapis` package, so checks run the same in CI.
- `internal/setting` imports only the standard library and uses no reflection: only a settings struct's `Bind` maps a key to a field, and no struct tag does.
- Portable APIs expose only behavior all three agents can represent.
- An exported name has a use in non-test code, which `deadexport` in `scripts/check.sh` enforces.
- Package initialization has no external side effects, and nothing registers itself: the composition root calls each agent's and module's `Register`.
- A check or hook gets its settings only as a typed value its module bound through the `setting.Source` it was given; `common.Env` carries no settings.
- Merge helpers do not mutate caller-owned maps or slices.
