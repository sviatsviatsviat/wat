# Architecture

`wat` separates native hook protocols, portable policy, process dispatch, and
CLI orchestration. The central design rule is that protocol-specific behavior
stays in its agent package. `internal/portable` defines the portable model and
how to adopt it, each agent's `portable` subpackage adapts that agent to the
model.

## Dependency direction

```text
cmd/wat
  -> cmd/wat/internal/*
  -> internal/modules
  -> internal/agent/{claude,copilot,cursor}/portable   (their Manifests, to resolve portable hooks)

cmd/wat/internal/dispatch, cmd/wat/internal/doctor, cmd/wat/internal/installcfg
  -> cmd/wat/internal/config
  -> internal/module
  -> internal/hookkit

cmd/wat/internal/config
  -> internal/module
  -> internal/hookkit
  -> github.com/BurntSushi/toml

internal/modules
  -> internal/module
  -> internal/portable/<event>

internal/module
  -> internal/hookkit

internal/portable/<event>
  -> internal/portable/model, internal/portable/adapt
  -> internal/module
  -> internal/hookkit

internal/agent/{claude,copilot,cursor}/portable
  -> internal/portable, internal/portable/<event>, internal/portable/model, internal/portable/adapt
  -> internal/agent/<agent>
  -> internal/module

internal/portable
  -> internal/portable/<event>
  -> internal/module

internal/agent/claude, internal/agent/copilot, internal/agent/cursor
  -> internal/hookkit
  -> internal/module            (the event packages' Hook types only)
```

The only third-party runtime dependency is the TOML parser, imported by
`cmd/wat/internal/config` alone.
Portable defines the model and how to adopt it, and imports no agent; each agent
owns its adapter. The only agent packages that import portable are the `portable`
subpackages. The rest of an agent's packages, the native wire protocol, never
import portable.

## Package responsibilities

### `cmd/wat`

The command root owns argument parsing, help text, and process exit codes.
Behavior lives in focused `cmd/wat/internal` packages, each described by its
own package documentation, with filesystem, environment, process, and I/O
dependencies injected so it can be tested without mutating the developer's
machine. `config` loads and validates `.wat/*.toml` and yields the hooks of the
enabled modules; `hookcmd` (`wat hook`), `checkrun` (`wat check`), `installcfg`
(`wat install`), `doctor` and `initproj` (`wat init`) work from that
configuration and the module list; `hostconfig` and `paths` describe the
agents' native config files.

### `e2e`

The [`e2e`](../e2e/) package owns public end-to-end coverage.

### `cmd/wat/internal/dispatch`

`dispatch` is the process boundary of `wat hook`: for one agent and native
event it selects the hooks of the enabled modules that target it, in
module and hook order, decodes the payload once, invokes each hook with its
module's `module.Env`, folds the outputs and encodes once. The package
documentation describes the cycle and the merge order. The same
`hookkit.Target` lists that it selects by are what `wat install` and
`wat doctor` read through `config.Config`, so which events are installed is
never maintained in a separate CLI table.

### Per-agent packages

`internal/agent/claude`, `internal/agent/copilot`, and `internal/agent/cursor` own their complete native wire
contracts:

- event-name and dialect constants;
- typed event payloads and embedded native envelopes;
- typed result builders and sealed outputs;
- output merge, stop, encode, and exit behavior;
- decode errors that name the agent.

Wire fields and native concepts shared by several events stay in the owning
agent. Each agent's protocol can evolve independently.

### `internal/portable`

Portable owns the normalized hook model and how compiled-in modules adopt it.
Each agent's adapter owns the mapping between portable events and its native
protocol. The CLI resolves portable hooks to native targets before validation,
installation, or dispatch.

Canonical tool names and typed portable inputs live in
`internal/portable/tools`. Native names are always preserved on `ToolCall.Native`;
normalization must not discard protocol information.

Portable APIs expose only behavior that all three agents can represent
honestly. Agent-specific fields such as Claude session environment or Cursor
prompt blocking remain in the native agent packages.

### `internal/module` and `internal/modules`

`internal/module` defines the contracts for checks, findings, and hooks.
`internal/modules` owns the module list compiled into wat. Project configuration
selects the enabled modules and checks. A check can report violations while
completing successfully. An execution error means the check could not finish.

### `internal/hookkit`

`hookkit` is the protocol machinery the native agent packages share. Their
package roots should expose typed concepts, not general-purpose hookkit helpers
merely for convenience.

## Architectural invariants

- Native agent packages never import `internal/portable`.
- Native wire encoding stays inside the owning agent package.
- `wat install` and `wat doctor` derive native events from the `Targets` of the
  enabled modules' hooks; the CLI keeps no event table of its own.
- The TOML parser is the only third-party runtime dependency and only
  `cmd/wat/internal/config` imports it.
- Checks import no hook or agent packages, so they run the same in CI.
- Portable APIs expose only behavior all three agents can represent.
- Package initialization has no external side effects.
- Merge helpers do not mutate caller-owned maps or slices.
