# Architecture

`wat` separates native hook protocols, portable policy, process dispatch, and CLI orchestration. The central design rule is that protocol-specific behavior stays in its agent package. `internal/hookapis/portable` defines the portable model and how to adopt it, each agent's `portable` subpackage adapts that agent to the model, and the agent package's `Register` adds the agent, with that adapter and everything else the CLI needs to know about it.

## Dependency direction

```text
cmd/wat                         (the composition root)
  -> cmd/wat/internal/*           (the command packages and shared)
  -> internal/modules/<module>, internal/hookapis/<agent>      (each registered by its Register)
  -> internal/**                (nothing in internal imports cmd)
  -> internal/settings            (the Config that the module list hands to the registry)
  -> the standard library       (and Kong, in cmd/wat only)

cmd/wat/internal/<command>cmd   (one package per command)
  -> cmd/wat/internal/shared      (never another command package)

cmd/wat/internal/hookcmd, cmd/wat/internal/installcmd, cmd/wat/internal/doctorcmd, cmd/wat/internal/shared
  -> internal/hookapis/common     (never an agent package: what is agent-specific comes from the common.Registry)

cmd/wat/internal/shared
  -> internal/modules, internal/checksapi
  -> internal/settings            (shared reads .wat.json into the settings.Config that modules merge their settings from)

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
  -> its portable subpackage    (for Register)
  -> internal/hookapis/portable (an agent's portable subpackage adapts it; the native packages do not)
```

`internal/hookapis` holds the packages that define hooks: `common`, the shared base; `portable`, the normalized model; and one package per agent. Every package in it may import `common`. Only `claude`, `copilot` and `cursor` may import `portable`; any other import between two of them is forbidden. `common` imports no other package of the repository.

The only third-party runtime dependency is [Kong](decisions/0001-parse-the-command-line-with-kong.md), imported by the command package `cmd/wat` alone. The nested module `tools/lint` requires the two packages its lint plugin needs and ships nothing. Apart from Kong, `cmd/wat` and its packages import only `internal` and the standard library. Portable defines the model and how to adopt it, and imports no agent; each agent owns its adapter in its `portable` subpackage.

## Package responsibilities

### `cmd/wat`

`cmd/wat` is the composition root: it decides which agents and modules make up the CLI, wires the commands and initializes their dependencies. It owns the command names and summaries, the parsing and the process exit code, and knows no agent's protocol and no module's settings. It holds no command's behavior: each command is a package of its own under `cmd/wat/internal`, which is handed what it needs and so can be tested without touching the developer's machine.

### `cmd/wat/internal`

It holds one package per command, named `<command>cmd`, and `shared`, and nothing else. A command package declares its command's arguments, help and exit status, and owns everything only that command needs. `shared` owns what two or more commands need: exit statuses, finding an agent by name, reading hook config files, and loading the project from `.wat.json`. Which agents exist, where each keeps its hooks and in what format come from the `common.Registry` that `cmd/wat` fills, so no command names an agent.

### `e2e`

The [`e2e`](../e2e/) package owns public end-to-end coverage.

### `cmd/wat/internal/hookcmd`

`hookcmd` is the process boundary of `wat hook`: for one agent and native event it selects the hooks of the enabled modules that target it, in module and hook order, decodes the payload once, invokes each hook with the repository's `common.Env`, folds the outputs and encodes once. The same `common.Target` lists that it selects by are what `wat install` and `wat doctor` derive from their supplied hooks, so which events are installed is never maintained in a separate CLI table.

### Per-agent packages

`internal/hookapis/claude`, `internal/hookapis/copilot`, and `internal/hookapis/cursor` own the native wire contracts of the events wat handles:

- event names and the agent name;
- typed event payloads, with the fields wat reads, and embedded native envelopes;
- typed result builders and outputs;
- output merge, stop, encode, and exit behavior;
- decode errors that name the agent;
- the hook config file: its path and format, and the settings in it that turn hooks off;
- the `common.Doctor` that `wat doctor` runs for the agent, added by `Register`.

Wire fields and native concepts shared by several events stay in the owning agent. Each agent's protocol can evolve independently.

### `internal/hookapis/portable`

Portable owns the normalized hook model and how compiled-in modules adopt it. Each agent's adapter owns the mapping between portable events and its native protocol, and the agent package's `Register` adds a `common.Agent` holding the adapter's manifest to the `common.Registry` that the composition root creates. The `modules.Registry` resolves a module's portable hooks to native targets with that registry when the module registers, before validation, installation, or dispatch.

Canonical tool names and typed portable inputs live in `internal/hookapis/portable/tools`. Native names are always preserved on `ToolCall.Native`; normalization must not discard protocol information.

Portable APIs expose only behavior that all three agents can represent honestly. Agent-specific behavior, such as Cursor's exit code for a denied permission, remains in the native agent packages.

### `internal/settings`

`internal/settings` is the contract between a module and the configuration: a module owns one settings struct, whose json tags are the keys of its object in `.wat.json`, with its defaults and validation, so the loader knows no field. The struct holds the module's `enabled`, one nested struct per check, with its own `enabled` and the check's settings, and the settings of its hooks. A module passes its defaults to `Registry.Module`, which has the `Config` that the composition root gave the registry merge the file over them. `go doc ./internal/settings` shows how a settings object is decoded and the rules.

### `internal/modules` and `internal/checksapi`

Each module merges its settings during registration and adds its individual checks and hooks in execution order, through the handle that applies the module's switch. The registry keeps only the checks whose module and object leave them enabled, so to `wat check` a disabled check does not exist, and a module that is off adds no hooks. A check can report violations while completing successfully. An execution error means the check could not finish.

### `internal/hookapis/common`

`common` is the protocol machinery the native agent packages share, and the contracts (`Hook`, `Env`, `Group`, `Manifest`, `HookConfig`, `Doctor`, and the `Registry` of agents) that modules, agents, portable and the CLI use. So are the wat hook command line that `wat install` writes and `wat doctor` recognizes, and the checks of installed entries that every agent's `Doctor` shares. The config format that Copilot and Cursor share is there too. Package roots of the agents should expose typed concepts, not general-purpose `common` helpers merely for convenience.

## Architectural invariants

- Inside `internal/hookapis`, every package may import `common`, only `claude`, `copilot` and `cursor` may import `portable`, and no other package imports another. `depguard` in `.golangci.yml` enforces this.
- `cmd/wat/internal` holds only the command packages and `shared`. A command package imports no other command package, and `shared` imports none. `depguard` in `.golangci.yml` enforces this: `cmd/wat/internal` can import only `shared` from `cmd/wat`, and the command package only `shared` and the command packages.
- Outside an agent package's own tree, only the command package `cmd/wat` imports it, to call its `Register`; this covers tests. Everything else takes what is agent-specific from the `common.Registry`. `depguard` in `.golangci.yml` enforces this.
- The command package `cmd/wat`, tests included, imports no package below `internal/hookapis/<name>`. `depguard` in `.golangci.yml` enforces this.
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
