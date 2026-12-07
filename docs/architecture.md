# Architecture

`wat` separates native hook protocols, portable policy, process dispatch, and CLI orchestration. The central design rule is that protocol-specific behavior stays in its agent package. `internal/hookapis/portable` defines the portable model and how to adopt it, each agent's `portable` subpackage adapts that agent to the model.

## Dependency direction

```text
cmd/wat
  -> cmd/wat/internal/*
  -> internal/**                (nothing in internal imports cmd)
  -> the standard library       (and the TOML parser, in cmd/wat/internal/config only)

cmd/wat/internal/config, cmd/wat/internal/initproj
  -> internal/setting             (config parses into a setting.Table and renders a setting.Doc)

cmd/wat/internal/dispatch, cmd/wat/internal/doctor, cmd/wat/internal/installcfg
  -> cmd/wat/internal/config
  -> internal/modules, internal/hookapis/common

internal/modules
  -> internal/modules/<module>  (the checks and hooks of one module)
  -> internal/checksapi
  -> internal/setting
  -> internal/hookapis/common
  -> internal/hookapis/portable/<event>

internal/modules/<module>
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
  -> internal/checksapi         (the Finding type of Env.Checks)

internal/hookapis/portable      (and its event packages)
  -> internal/hookapis/common

internal/hookapis/{claude,copilot,cursor}
  -> internal/hookapis/common
  -> internal/hookapis/portable (an agent's portable subpackage adapts it; the native packages do not)
```

`internal/hookapis` holds the packages that define hooks: `common`, the shared base; `portable`, the normalized model; and one package per agent. Every package in it may import `common`. Only `claude`, `copilot` and `cursor` may import `portable`; any other import between two of them is forbidden. `common` imports only `internal/checksapi`.

The only third-party runtime dependency is the TOML parser, imported by `cmd/wat/internal/config` alone. The root `cmd/wat` and its packages import only `internal` and the standard library. Portable defines the model and how to adopt it, and imports no agent; each agent owns its adapter in its `portable` subpackage.

## Package responsibilities

### `cmd/wat`

The command root owns argument parsing, help text, and process exit codes. Behavior lives in focused `cmd/wat/internal` packages, each described by its own package documentation, with filesystem, environment, process, and I/O dependencies injected so it can be tested without mutating the developer's machine. `config` loads and validates `.wat/*.toml` and yields the hooks of the enabled modules; `hookcmd` (`wat hook`), `checkrun` (`wat check`), `installcfg` (`wat install`), `doctor` and `initproj` (`wat init`) work from that configuration and the module list; `hostconfig` and `paths` describe the agents' native config files.

### `e2e`

The [`e2e`](../e2e/) package owns public end-to-end coverage.

### `cmd/wat/internal/dispatch`

`dispatch` is the process boundary of `wat hook`: for one agent and native event it selects the hooks of the enabled modules that target it, in module and hook order, decodes the payload once, invokes each hook with its module's `common.Env`, folds the outputs and encodes once. The package documentation describes the cycle and the merge order. The same `common.Target` lists that it selects by are what `wat install` and `wat doctor` read through `config.Config`, so which events are installed is never maintained in a separate CLI table.

### Per-agent packages

`internal/hookapis/claude`, `internal/hookapis/copilot`, and `internal/hookapis/cursor` own their complete native wire contracts:

- event-name and dialect constants;
- typed event payloads and embedded native envelopes;
- typed result builders and sealed outputs;
- output merge, stop, encode, and exit behavior;
- decode errors that name the agent.

Wire fields and native concepts shared by several events stay in the owning agent. Each agent's protocol can evolve independently.

### `internal/hookapis/portable`

Portable owns the normalized hook model and how compiled-in modules adopt it. Each agent's adapter owns the mapping between portable events and its native protocol. The CLI resolves portable hooks to native targets before validation, installation, or dispatch.

Canonical tool names and typed portable inputs live in `internal/hookapis/portable/tools`. Native names are always preserved on `ToolCall.Native`; normalization must not discard protocol information.

Portable APIs expose only behavior that all three agents can represent honestly. Agent-specific fields such as Claude session environment or Cursor prompt blocking remain in the native agent packages.

### `internal/setting`

`internal/setting` is how a check, or a module for its hooks, owns the mapping between its settings struct and its TOML table. The struct implements `Settings`, whose `Bind` method declares each key in the style of the standard `flag` package: the key, a pointer to the field, the default, a one-line description and the checks that reject a value. wat runs `Bind` in three modes: to set the defaults, to read a `Table` that a TOML parser produced, and to write the `Doc` that `wat init` renders, so reading and writing cannot drift apart and the loader knows no field. The package uses reflection nowhere and imports only the standard library; the TOML parser, which turns file text into a `Table` and renders a `Doc`, stays in `cmd/wat/internal/config`. A rule that module code owns, such as a glob or a regular expression, stays in the module package and reaches the binding as a check function.

### `internal/modules` and `internal/checksapi`

`internal/modules` defines a module, validates the module list, lists the modules compiled into wat and resolves their portable hooks. Each module's checks and hooks live in its own package, `internal/modules/<module>`, which `modules.All` lists with the module's name and summary; a module package does not import `internal/modules`, so the list can import every module. Project configuration selects the enabled modules and checks. `internal/checksapi` defines checks, findings and the `Repo` a check inspects; a check with settings is made by `checksapi.New` with its settings type, so the check's code receives typed settings without a cast, and a module's hooks read theirs with `common.SettingsOf`, the one cast of hook settings. A check can report violations while completing successfully. An execution error means the check could not finish.

### `internal/hookapis/common`

`common` is the protocol machinery the native agent packages share, and the hook contracts (`Hook`, `Env`, `Group`, `Manifest`) that modules, agents and portable all use. Package roots of the agents should expose typed concepts, not general-purpose `common` helpers merely for convenience.

## Architectural invariants

- Inside `internal/hookapis`, every package may import `common`, only `claude`, `copilot` and `cursor` may import `portable`, and no other package imports another. `depguard` in `.golangci.yml` enforces this.
- Nothing under `internal` imports `cmd`; `cmd/wat` imports only `internal` and the standard library.
- Native wire encoding stays inside the owning agent package.
- `wat install` and `wat doctor` derive native events from the `Targets` of the enabled modules' hooks; the CLI keeps no event table of its own.
- The TOML parser is the only third-party runtime dependency and only `cmd/wat/internal/config` imports it.
- `internal/checksapi` imports no `internal/hookapis` package, so checks run the same in CI.
- `internal/setting` imports only the standard library and uses no reflection: only a settings struct's `Bind` maps a key to a field, and no struct tag does.
- Portable APIs expose only behavior all three agents can represent.
- Package initialization has no external side effects.
- Merge helpers do not mutate caller-owned maps or slices.
