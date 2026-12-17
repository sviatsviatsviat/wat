# Architecture

`wat` separates native hook protocols, portable policy, process dispatch, and CLI orchestration. The central design rule is that protocol-specific behavior stays in its agent package or in that agent's adapter package. The agents are `claude`, `copilot`, `cursor` and `portable`, the abstract one, whose hooks no tool sends; an adapter package in `internal/adapters` makes the hooks of one agent of the hooks of another, and an adapter is registered apart from the agents.

## Dependency direction

```text
cmd/wat                         (the composition root)
  -> cmd/wat/internal/*           (the command packages)
  -> internal/core/composition    (the Registry it fills and takes each command's handlers from)
  -> internal/modules/<module>, internal/agents/<agent>, internal/adapters/portable<agent>      (each registered by its Register)
  -> internal/**                (nothing in internal imports cmd)
  -> internal/core/settings       (the Config that cmd/wat builds from .wat.json for the Registry)
  -> the standard library       (and Kong, in cmd/wat only)

cmd/wat/internal/<command>cmd   (one package per command)
  -> internal/core/cli            (shared command contracts)

cmd/wat/internal/hookcmd, cmd/wat/internal/installcmd, cmd/wat/internal/doctorcmd
  -> internal/core/runner, internal/core/install, internal/core/doctor   (never internal/agents or internal/adapters: what is agent-specific comes from the composition.Registry)
  -> internal/core/hooks          (the Hook of their deps, the HookCommandParser, the JSONObject of a Doctor's Settings)

internal/core/cli
  -> the standard library       (nothing else in the repository)

internal/modules/<module>
  -> internal/core/composition    (the Registry and the Module its Register adds checks and hooks to)
  -> internal/core/checks
  -> internal/core/settings       (Switch, and the rules of its settings)
  -> internal/agents/portable/<event>
  -> internal/core/hooks          (Hook, Env and Target, which its hooks are written with)
  -> internal/modules/internal/*  (what modules share: git and the guards' consent code)

internal/core/checks
  -> the standard library       (nothing else in the repository)

internal/core/settings
  -> the standard library       (nothing else in the repository)

internal/core/hooks
  -> the standard library       (nothing else in the repository)

internal/core/adapters, internal/core/runner, internal/core/install, internal/core/doctor
  -> internal/core/hooks

internal/core/composition
  -> internal/core/runner, internal/core/install, internal/core/doctor   (what it builds for each agent registered)
  -> internal/core/adapters       (the Adapters it adapts the modules' hooks with)
  -> internal/core/checks, internal/core/hooks, internal/core/settings   (the modules' checks and hooks, and the Config their settings bind from)

internal/agents/common
  -> internal/core/hooks          (the HookConfig of the format Copilot and Cursor share)

internal/agents/portable      (and its event packages)
  -> internal/agents/common
  -> internal/core/hooks

internal/agents/{claude,copilot,cursor}
  -> internal/core/composition    (the Registry its Register adds the agent to)
  -> internal/core/doctor         (the Diagnosis of settings in its hook config file that turn hooks off, where it has them)
  -> internal/agents/common
  -> internal/core/hooks        (the types of its hook config file, and the Target, Decoder and Responder of its events)

internal/adapters/common        (what the adapter packages share)
  -> internal/core/adapters
  -> internal/core/hooks
  -> internal/agents/portable

internal/adapters/portable<agent>
  -> internal/core/composition    (the Registry its Register adds the adapter to)
  -> internal/core/adapters       (the Adapter and Emit)
  -> internal/agents/common
  -> internal/core/hooks
  -> internal/adapters/common
  -> internal/agents/portable (the agent it adapts from)
  -> internal/agents/<agent>/...  (the agent it adapts to)
```

`internal/agents`, `internal/adapters` and `internal/modules` are directories, not packages. `internal/agents` holds one package per agent, `portable` being the abstract one, and `common`, what the agents share; `internal/adapters` holds one package per adapter and `common`, what the adapters share; `internal/modules` holds one package per module and, in `internal/modules/internal`, what modules share. Every agent and adapter package may import `internal/agents/common`. Only the adapter packages import the agents they adapt between, and no agent imports another. `internal/agents/common` imports `internal/core/hooks` and no other package of the repository.

The only third-party runtime dependency is [Kong](decisions/0001-parse-the-command-line-with-kong.md), imported by the command package `cmd/wat` alone. The nested module `tools/lint` requires the two packages its lint plugin needs and ships nothing. Apart from Kong, `cmd/wat` and its packages import only `internal` and the standard library. Portable imports no agent.

## Package responsibilities

### `cmd/wat`

`cmd/wat` is the composition root: it decides which agents and modules make up the CLI, wires the commands and initializes their dependencies. It owns the command names and summaries, the parsing and the process exit code, and knows no agent's protocol and no module's settings. It holds no command's behavior: each command is a package of its own under `cmd/wat/internal`, which is handed what it needs and so can be tested without touching the developer's machine.

### `cmd/wat/internal`

It holds one package per command, named `<command>cmd`. Each package owns its command's arguments, help, and behavior. Commands return errors to the composition root, which reports them and exits 1. The composition root also supplies the result callback for checks, diagnosis, and agent hooks. It supplies `hookcmd`, `installcmd` and `doctorcmd` with their per-agent handlers from the `composition.Registry`, keeping native protocol details in the agent packages.

### `e2e`

The [`e2e`](../e2e/) package owns public end-to-end coverage.

### `cmd/wat/internal/hookcmd`

`hookcmd` is the process boundary of `wat hook`: it picks the `runner.Runner` of the agent and hands it the event and the hooks of the enabled modules. The runner gets the agent's native hooks, selects those that target the event, in module and hook order, decodes the payload once, runs each hook with the repository's `hooks.Env`, folds the outputs and encodes once. `wat install` and `wat doctor` derive the events from the `hooks.Target` of the same hooks, so which events are installed is never maintained in a separate CLI table.

### Per-agent packages

`internal/agents/claude`, `internal/agents/copilot`, and `internal/agents/cursor` own the native wire contracts of the events wat handles:

- event names and the agent name;
- typed event payloads, with the fields wat reads, and embedded native envelopes;
- typed result builders and outputs;
- output merge, stop, encode, and exit behavior;
- decode errors that name the agent;
- the hook config file: its path and format, and the settings in it that turn hooks off.

Wire fields and native concepts shared by several events stay in the owning agent. Each agent's protocol can evolve independently. Its `event` package, and its `tools` package where it has one, hold what its adapter packages build its hooks from.

### `internal/adapters`

An adapter package owns the mapping between the hooks of one agent and those of another. `portableclaude`, `portablecopilot` and `portablecursor` map the portable events to one agent's native protocol, and each has a `Register` that `cmd/wat` calls apart from the agents'. Asked for the hooks of an agent, the `composition.Registry` returns, in the order modules added them, the hooks that target it and what the adapters to it make of the others; dispatch, installation and diagnosis therefore see native hooks only. `internal/adapters/common` holds what the three share in terms of the portable agent; `internal/core/adapters` holds the `Adapter` contract and `Emit`, which maps a hook's event and result between any two agents.

### `internal/agents/portable`

Portable is the abstract agent: it owns the hooks that modules write, with the events and results that all three native agents can represent. Its hooks target `model.Dialect`. It has no wire protocol, so there is no runner, installer or `Register` for it.

Canonical tool names and typed portable inputs live in `internal/agents/portable/tools`. Native names are always preserved on `ToolCall.Native`; normalization must not discard protocol information.

Portable APIs expose only behavior that all three agents can represent honestly. Agent-specific behavior, such as Cursor's exit code for a denied permission, remains in the native agent packages.

### `internal/core/settings`

`internal/core/settings` is the contract between a module and the configuration: a module owns one settings struct, whose json tags are the keys of its object in `.wat.json`, with its defaults and validation, so the loader knows no field. The struct holds the module's `enabled`, one nested struct per check, with its own `enabled` and the check's settings, and the settings of its hooks. A module passes its defaults and its validation to `Registry.Module`, which has the `Config` that the composition root gave the registry merge the file over them. `go doc ./internal/core/settings` shows how a settings object is decoded and the rules.

### `internal/core/hooks`

`internal/core/hooks` holds the hook contracts the packages that define and run hooks share, and what wat reads and writes in an agent's hook config file. The contracts are `Hook` and `NewHook`, `Env` and `Target`, and the `Decoder`, `Responder` and `Events` an agent registers its native events with. The config file's side is the format each agent supplies (`HookConfig`), its installed commands, the wat hook command lines among them (`HookCommand`) and the JSON object that keeps a file's key order.

### `internal/core/composition`

The `Registry` is what wat is made of: the agents, the adapters and the modules' checks and hooks. The composition root registers the agents, the adapters and, when `.wat.json` loads, the modules, and hands each command what it needs from the Registry, which adapts the modules' hooks when a command asks for the hooks of an agent. For each agent the Registry builds a `runner.Runner`, an `install.Installer` and a `doctor.Doctor` from the agent's `hooks.HookConfig`, decoders and responders: dispatch, installation and diagnosis live in `internal/core` and know no agent's protocol.

### `internal/modules` and `internal/core/checks`

Each module merges its settings during registration and adds its individual checks and hooks in execution order, through the handle that applies the module's switch. The registry keeps only the checks whose module and object leave them enabled, so to `wat check` a disabled check does not exist, and a module that is off adds no hooks. A check can report violations while completing successfully. An execution error means the check could not finish.

### `internal/agents/common`

`common` holds the native protocol helpers that several agent packages share: tool inputs and names, wire fields, encoding and merge helpers, and the config format that Copilot and Cursor share. It holds no behavior of wat's own. Package roots of the agents should expose typed concepts, not general-purpose `common` helpers merely for convenience.

## Architectural invariants

- Among the packages under `internal/agents` and `internal/adapters`, every one may import `internal/agents/common`, only the adapter packages import an agent package or `internal/adapters/common`, no adapter package imports another, and no agent package imports another. `depguard` in `.golangci.yml` enforces this.
- `cmd/wat/internal` holds only command packages. Each command package imports only the standard library and packages under `internal`. `depguard` in `.golangci.yml` enforces the import rule.
- `internal/core` imports only the standard library and `internal/core`, so checks run the same in CI: `hooks`, `checks`, `settings` and `cli` import only the standard library, `adapters`, `runner`, `install` and `doctor` also `hooks`, and `composition` the rest of `internal/core`. Packages can import them for shared contracts. `depguard` in `.golangci.yml` enforces this.
- Outside the tree of an agent, only the adapter packages that adapt from or to it import it, with the command package `cmd/wat` for the `Register` of `claude`, `copilot` and `cursor`, and the modules for `portable`, which they write hooks for; this covers tests. Everything else takes what is agent-specific from the `composition.Registry`. `depguard` in `.golangci.yml` enforces this.
- The command package `cmd/wat`, tests included, imports no package below `internal/agents/<name>`. `depguard` in `.golangci.yml` enforces this.
- Nothing under `internal` imports `cmd`; apart from the dependency below, `cmd/wat` imports only `internal` and the standard library.
- Native wire encoding stays inside the owning agent package.
- `wat install` and `wat doctor` derive native events from the `Target` of the enabled modules' hooks; the CLI keeps no event table of its own.
- The only third-party runtime dependency is Kong, which only the command package `cmd/wat` imports.
- Portable APIs expose only behavior all three agents can represent.
- An exported name has a use in non-test code, and an exported func, const or var has one in another package, which `deadexport` in `scripts/check.sh` enforces.
- Package initialization has no external side effects, and nothing registers itself: the composition root calls each agent's, adapter's and module's `Register`.
- A check or hook gets its settings only as a typed value its module got from `Registry.Module`; `hooks.Env` carries no settings.
- Merge helpers do not mutate caller-owned maps or slices.
