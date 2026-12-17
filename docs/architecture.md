# Architecture

`wat` separates native hook protocols, portable policy, process dispatch, and CLI orchestration. The central design rule is that protocol-specific behavior stays in its agent package. `internal/hookapis/portable` defines the portable model and how to adopt it, each agent's `portable` subpackage adapts that agent to the model, and the agent package's `Register` adds the agent, with that adapter and everything else the CLI needs to know about it.

## Dependency direction

```text
cmd/wat                         (the composition root)
  -> cmd/wat/internal/*           (the command packages)
  -> internal/modules/<module>, internal/hookapis/<agent>      (each registered by its Register)
  -> internal/**                (nothing in internal imports cmd)
  -> internal/core/settings       (the Config that cmd/wat builds from .wat.json for the module registry)
  -> the standard library       (and Kong, in cmd/wat only)

cmd/wat/internal/<command>cmd   (one package per command)
  -> internal/core/cli            (shared command contracts)

cmd/wat/internal/hookcmd, cmd/wat/internal/installcmd, cmd/wat/internal/doctorcmd
  -> internal/hookapis/common     (never an agent package: what is agent-specific comes from the common.Registry)

cmd/wat/internal/doctorcmd      (its tests)
  -> internal/core/hooks          (the JSONObject of a Doctor's Settings)

internal/core/cli
  -> the standard library       (nothing else in the repository)

internal/modules
  -> internal/core/checks
  -> internal/hookapis/common
  -> internal/core/settings       (the Config that Registry.Module binds each module's settings from)

internal/modules/<module>
  -> internal/modules             (the Registry and the Module its Register adds checks and hooks to)
  -> internal/core/checks
  -> internal/core/settings       (Switch, and the rules of its settings)
  -> internal/hookapis/common, internal/hookapis/portable/<event>
  -> internal/modules/internal/*  (what modules share: git and the guards' consent code)

internal/core/checks
  -> the standard library       (nothing else in the repository)

internal/core/settings
  -> the standard library       (nothing else in the repository)

internal/core/hooks
  -> the standard library       (nothing else in the repository)

internal/hookapis/common
  -> internal/core/hooks

internal/hookapis/portable      (and its event packages)
  -> internal/hookapis/common

internal/hookapis/{claude,copilot,cursor}
  -> internal/hookapis/common
  -> internal/core/hooks        (the types of its hook config file)
  -> its portable subpackage    (for Register)
  -> internal/hookapis/portable (an agent's portable subpackage adapts it; the native packages do not)
```

`internal/hookapis` holds the packages that define hooks: `common`, the shared base; `portable`, the normalized model; and one package per agent. Every package in it may import `common`. Only `claude`, `copilot` and `cursor` may import `portable`; any other import between two of them is forbidden. `common` imports `internal/core/hooks` and no other package of the repository.

The only third-party runtime dependency is [Kong](decisions/0001-parse-the-command-line-with-kong.md), imported by the command package `cmd/wat` alone. The nested module `tools/lint` requires the two packages its lint plugin needs and ships nothing. Apart from Kong, `cmd/wat` and its packages import only `internal` and the standard library. Portable defines the model and how to adopt it, and imports no agent; each agent owns its adapter in its `portable` subpackage.

## Package responsibilities

### `cmd/wat`

`cmd/wat` is the composition root: it decides which agents and modules make up the CLI, wires the commands and initializes their dependencies. It owns the command names and summaries, the parsing and the process exit code, and knows no agent's protocol and no module's settings. It holds no command's behavior: each command is a package of its own under `cmd/wat/internal`, which is handed what it needs and so can be tested without touching the developer's machine.

### `cmd/wat/internal`

It holds one package per command, named `<command>cmd`. Each package owns its command's arguments, help, and behavior. Commands return errors to the composition root, which reports them and exits 1. The composition root also supplies the result callback for checks, diagnosis, and agent hooks. It supplies `hookcmd`, `installcmd` and `doctorcmd` with their per-agent handlers from `common.Registry`, keeping native protocol details in the agent packages.

### `e2e`

The [`e2e`](../e2e/) package owns public end-to-end coverage.

### `cmd/wat/internal/hookcmd`

`hookcmd` is the process boundary of `wat hook`: it picks the `common.Runner` of the agent and hands it the event and the hooks of the enabled modules. The runner gets the agent's native hooks, selects those that target the event, in module and hook order, decodes the payload once, runs each hook with the repository's `common.Env`, folds the outputs and encodes once. `wat install` and `wat doctor` derive the events from the `common.Target` of the same hooks, so which events are installed is never maintained in a separate CLI table.

### Per-agent packages

`internal/hookapis/claude`, `internal/hookapis/copilot`, and `internal/hookapis/cursor` own the native wire contracts of the events wat handles:

- event names and the agent name;
- typed event payloads, with the fields wat reads, and embedded native envelopes;
- typed result builders and outputs;
- output merge, stop, encode, and exit behavior;
- decode errors that name the agent;
- the hook config file: its path and format, and the settings in it that turn hooks off.

Wire fields and native concepts shared by several events stay in the owning agent. Each agent's protocol can evolve independently.

### `internal/hookapis/portable`

Portable owns the normalized hook model and how compiled-in modules adopt it. A portable hook is a `common.Hook` whose `Target.Agent` is `model.Dialect`, which names no agent. Each agent's adapter owns the mapping between portable events and its native protocol, and the agent package's `Register` supplies that adapter to `common.Registry` for its handlers. The `modules.Registry` keeps each hook a module adds under its own target, with what every agent's adapter makes of it; dispatch, installation and diagnosis ask for the hooks of one agent, so they see native hooks only.

Canonical tool names and typed portable inputs live in `internal/hookapis/portable/tools`. Native names are always preserved on `ToolCall.Native`; normalization must not discard protocol information.

Portable APIs expose only behavior that all three agents can represent honestly. Agent-specific behavior, such as Cursor's exit code for a denied permission, remains in the native agent packages.

### `internal/core/settings`

`internal/core/settings` is the contract between a module and the configuration: a module owns one settings struct, whose json tags are the keys of its object in `.wat.json`, with its defaults and validation, so the loader knows no field. The struct holds the module's `enabled`, one nested struct per check, with its own `enabled` and the check's settings, and the settings of its hooks. A module passes its defaults and its validation to `Registry.Module`, which has the `Config` that the composition root gave the registry merge the file over them. `go doc ./internal/core/settings` shows how a settings object is decoded and the rules.

### `internal/core/hooks`

`internal/core/hooks` holds what wat reads and writes in an agent's hook config file: the format each agent supplies (`HookConfig`), its installed commands and the JSON object that keeps a file's key order.

### `internal/modules` and `internal/core/checks`

Each module merges its settings during registration and adds its individual checks and hooks in execution order, through the handle that applies the module's switch. The registry keeps only the checks whose module and object leave them enabled, so to `wat check` a disabled check does not exist, and a module that is off adds no hooks. A check can report violations while completing successfully. An execution error means the check could not finish.

### `internal/hookapis/common`

`common` is the protocol machinery the native agent packages share, and the contracts (`Hook`, `Env`, `Adapter`, and the `Registry` of agents) that modules, agents, portable and the CLI use. The config format that Copilot and Cursor share is there too. Package roots of the agents should expose typed concepts, not general-purpose `common` helpers merely for convenience.

## Architectural invariants

- Inside `internal/hookapis`, every package may import `common`, only `claude`, `copilot` and `cursor` may import `portable`, and no other package imports another. `depguard` in `.golangci.yml` enforces this.
- `cmd/wat/internal` holds only command packages. Each command package imports only the standard library and packages under `internal`. `depguard` in `.golangci.yml` enforces the import rule.
- `internal/core` imports only the standard library, so checks run the same in CI. Packages can import them for shared contracts. `depguard` in `.golangci.yml` enforces this.
- Outside an agent package's own tree, only the command package `cmd/wat` imports it, to call its `Register`; this covers tests. Everything else takes what is agent-specific from the `common.Registry`. `depguard` in `.golangci.yml` enforces this.
- The command package `cmd/wat`, tests included, imports no package below `internal/hookapis/<name>`. `depguard` in `.golangci.yml` enforces this.
- Nothing under `internal` imports `cmd`; apart from the dependency below, `cmd/wat` imports only `internal` and the standard library.
- Native wire encoding stays inside the owning agent package.
- `wat install` and `wat doctor` derive native events from the `Target` of the enabled modules' hooks; the CLI keeps no event table of its own.
- The only third-party runtime dependency is Kong, which only the command package `cmd/wat` imports.
- Portable APIs expose only behavior all three agents can represent.
- An exported name has a use in non-test code, and an exported func, const or var has one in another package, which `deadexport` in `scripts/check.sh` enforces.
- Package initialization has no external side effects, and nothing registers itself: the composition root calls each agent's and module's `Register`.
- A check or hook gets its settings only as a typed value its module got from `Registry.Module`; `common.Env` carries no settings.
- Merge helpers do not mutate caller-owned maps or slices.
