# Architecture

`wat` separates native hook protocols, portable policy, process dispatch, and CLI orchestration. The central design rule is that protocol-specific behavior stays in its agent package or in that agent's adapter package. The agents are `claude`, `copilot`, `cursor` and `portable`, the abstract one, whose hooks no tool sends; an adapter package in `internal/hookapis/adapters` makes the hooks of one agent of the hooks of another, and an adapter is registered apart from the agents.

## Dependency direction

```text
cmd/wat                         (the composition root)
  -> cmd/wat/internal/*           (the command packages)
  -> internal/modules/<module>, internal/hookapis/<agent>, internal/hookapis/adapters/portable<agent>      (each registered by its Register)
  -> internal/**                (nothing in internal imports cmd)
  -> internal/core/settings       (the Config that cmd/wat builds from .wat.json for the module registry)
  -> the standard library       (and Kong, in cmd/wat only)

cmd/wat/internal/<command>cmd   (one package per command)
  -> internal/core/cli            (shared command contracts)

cmd/wat/internal/hookcmd, cmd/wat/internal/installcmd, cmd/wat/internal/doctorcmd
  -> internal/hookapis/common     (never an agent package: what is agent-specific comes from the common.Registry)
  -> internal/core/hooks          (the Hook of their deps, the JSONObject of a Doctor's Settings)

internal/core/cli
  -> the standard library       (nothing else in the repository)

internal/modules
  -> internal/core/checks
  -> internal/core/hooks          (the Hook and Adapter of its Registry)
  -> internal/core/settings       (the Config that Registry.Module binds each module's settings from)

internal/modules/<module>
  -> internal/modules             (the Registry and the Module its Register adds checks and hooks to)
  -> internal/core/checks
  -> internal/core/settings       (Switch, and the rules of its settings)
  -> internal/hookapis/portable/<event>
  -> internal/core/hooks          (Hook, Env and Target, which its hooks are written with)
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
  -> internal/core/hooks

internal/hookapis/{claude,copilot,cursor}
  -> internal/hookapis/common
  -> internal/core/hooks        (the types of its hook config file, and the Target, Decoder and Responder of its events)

internal/hookapis/adapters      (what the adapter packages share)
  -> internal/hookapis/common
  -> internal/core/hooks
  -> internal/hookapis/portable

internal/hookapis/adapters/portable<agent>
  -> internal/hookapis/common
  -> internal/core/hooks
  -> internal/hookapis/adapters
  -> internal/hookapis/portable (the agent it adapts from)
  -> internal/hookapis/<agent>/...  (the agent it adapts to)
```

`internal/hookapis` holds the packages that define hooks: `common`, the shared base; one package per agent, `portable` being the abstract one; and `adapters`. Every package in it may import `common`. Only the packages in `adapters` import the agents they adapt between, and any other import between two of them is forbidden. `common` imports `internal/core/hooks` and no other package of the repository.

The only third-party runtime dependency is [Kong](decisions/0001-parse-the-command-line-with-kong.md), imported by the command package `cmd/wat` alone. The nested module `tools/lint` requires the two packages its lint plugin needs and ships nothing. Apart from Kong, `cmd/wat` and its packages import only `internal` and the standard library. Portable imports no agent.

## Package responsibilities

### `cmd/wat`

`cmd/wat` is the composition root: it decides which agents and modules make up the CLI, wires the commands and initializes their dependencies. It owns the command names and summaries, the parsing and the process exit code, and knows no agent's protocol and no module's settings. It holds no command's behavior: each command is a package of its own under `cmd/wat/internal`, which is handed what it needs and so can be tested without touching the developer's machine.

### `cmd/wat/internal`

It holds one package per command, named `<command>cmd`. Each package owns its command's arguments, help, and behavior. Commands return errors to the composition root, which reports them and exits 1. The composition root also supplies the result callback for checks, diagnosis, and agent hooks. It supplies `hookcmd`, `installcmd` and `doctorcmd` with their per-agent handlers from `common.Registry`, keeping native protocol details in the agent packages.

### `e2e`

The [`e2e`](../e2e/) package owns public end-to-end coverage.

### `cmd/wat/internal/hookcmd`

`hookcmd` is the process boundary of `wat hook`: it picks the `common.Runner` of the agent and hands it the event and the hooks of the enabled modules. The runner gets the agent's native hooks, selects those that target the event, in module and hook order, decodes the payload once, runs each hook with the repository's `hooks.Env`, folds the outputs and encodes once. `wat install` and `wat doctor` derive the events from the `hooks.Target` of the same hooks, so which events are installed is never maintained in a separate CLI table.

### Per-agent packages

`internal/hookapis/claude`, `internal/hookapis/copilot`, and `internal/hookapis/cursor` own the native wire contracts of the events wat handles:

- event names and the agent name;
- typed event payloads, with the fields wat reads, and embedded native envelopes;
- typed result builders and outputs;
- output merge, stop, encode, and exit behavior;
- decode errors that name the agent;
- the hook config file: its path and format, and the settings in it that turn hooks off.

Wire fields and native concepts shared by several events stay in the owning agent. Each agent's protocol can evolve independently. Its `event` and `tools` packages hold what its adapter packages build its hooks from.

### `internal/hookapis/adapters`

An adapter package owns the mapping between the hooks of one agent and those of another. `portableclaude`, `portablecopilot` and `portablecursor` map the portable events to one agent's native protocol, and each has a `Register` that `cmd/wat` calls apart from the agents'. The `modules.Registry` keeps each hook a module adds under its own target, with what the adapters from that target's agent make of it; dispatch, installation and diagnosis ask for the hooks of one agent, so they see native hooks only. The package `adapters` itself holds what the three share.

### `internal/hookapis/portable`

Portable is the abstract agent: it owns the hooks that modules write, with the events and results that all three native agents can represent. Its hooks target `model.Dialect`. It has no wire protocol, so there is no runner, installer or `Register` for it.

Canonical tool names and typed portable inputs live in `internal/hookapis/portable/tools`. Native names are always preserved on `ToolCall.Native`; normalization must not discard protocol information.

Portable APIs expose only behavior that all three agents can represent honestly. Agent-specific behavior, such as Cursor's exit code for a denied permission, remains in the native agent packages.

### `internal/core/settings`

`internal/core/settings` is the contract between a module and the configuration: a module owns one settings struct, whose json tags are the keys of its object in `.wat.json`, with its defaults and validation, so the loader knows no field. The struct holds the module's `enabled`, one nested struct per check, with its own `enabled` and the check's settings, and the settings of its hooks. A module passes its defaults and its validation to `Registry.Module`, which has the `Config` that the composition root gave the registry merge the file over them. `go doc ./internal/core/settings` shows how a settings object is decoded and the rules.

### `internal/core/hooks`

`internal/core/hooks` holds the hook contracts the packages that define and run hooks share, and what wat reads and writes in an agent's hook config file. The contracts are `Hook` and `NewHook`, `Env`, `Target` and `Adapter`, and the `Decoder`, `Responder` and `Events` an agent registers its native events with. The config file's side is the format each agent supplies (`HookConfig`), its installed commands and the JSON object that keeps a file's key order.

### `internal/modules` and `internal/core/checks`

Each module merges its settings during registration and adds its individual checks and hooks in execution order, through the handle that applies the module's switch. The registry keeps only the checks whose module and object leave them enabled, so to `wat check` a disabled check does not exist, and a module that is off adds no hooks. A check can report violations while completing successfully. An execution error means the check could not finish.

### `internal/hookapis/common`

`common` is the protocol machinery the native agent packages share, and the `Registry` that the agents register with and the CLI reads. The config format that Copilot and Cursor share is there too. Package roots of the agents should expose typed concepts, not general-purpose `common` helpers merely for convenience.

## Architectural invariants

- Inside `internal/hookapis`, every package may import `common`, only the packages in `adapters` import an agent package or `adapters`, no adapter package imports another, and no other package imports another. `depguard` in `.golangci.yml` enforces this.
- `cmd/wat/internal` holds only command packages. Each command package imports only the standard library and packages under `internal`. `depguard` in `.golangci.yml` enforces the import rule.
- `internal/core` imports only the standard library, so checks run the same in CI. Packages can import them for shared contracts. `depguard` in `.golangci.yml` enforces this.
- Outside the tree of an agent, only the adapter packages that adapt from or to it import it, with the command package `cmd/wat` for the `Register` of `claude`, `copilot` and `cursor`, and the modules for `portable`, which they write hooks for; this covers tests. Everything else takes what is agent-specific from the `common.Registry`. `depguard` in `.golangci.yml` enforces this.
- The command package `cmd/wat`, tests included, imports no package below `internal/hookapis/<name>`, but `adapters/portable<agent>` for their `Register`. `depguard` in `.golangci.yml` enforces this.
- Nothing under `internal` imports `cmd`; apart from the dependency below, `cmd/wat` imports only `internal` and the standard library.
- Native wire encoding stays inside the owning agent package.
- `wat install` and `wat doctor` derive native events from the `Target` of the enabled modules' hooks; the CLI keeps no event table of its own.
- The only third-party runtime dependency is Kong, which only the command package `cmd/wat` imports.
- Portable APIs expose only behavior all three agents can represent.
- An exported name has a use in non-test code, and an exported func, const or var has one in another package, which `deadexport` in `scripts/check.sh` enforces.
- Package initialization has no external side effects, and nothing registers itself: the composition root calls each agent's, adapter's and module's `Register`.
- A check or hook gets its settings only as a typed value its module got from `Registry.Module`; `hooks.Env` carries no settings.
- Merge helpers do not mutate caller-owned maps or slices.
