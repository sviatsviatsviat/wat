# Architecture

`wat` separates native hook protocols, portable policy, process dispatch, and
CLI orchestration. The central design rule is that protocol-specific behavior
stays in its agent package. `internal/portable` defines the portable model and
how to adopt it, each agent's `portable` subpackage adapts that agent to the
model, and the portable event packages compose the adapters.

## Decisions

Architectural decisions are recorded in [`decisions/`](decisions/).
[ADR-0001](decisions/0001-built-in-modules.md) moves wat from hook projects
that repositories author to modules compiled into wat; the sections below
describe the current code and are rewritten as that move lands.
`wat check` and the `internal/module` and `internal/modules` packages, with
`cmd/wat/internal/config` and `cmd/wat/internal/checkrun`, were its first step.
`wat hook`, `wat install`, `wat doctor` and `wat init` over the enabled
modules' hooks, which replaced `wat test`, are its second. Typed hooks, a
`module.Hook` per module entry, without names or configuration, in place of registrars and a registry, are its
third, and moving the former public SDK to `internal/portable` and
`internal/agent/*` is its fourth; nothing outside this repository imports them.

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
  -> internal/portable/<event>, internal/portable/model, internal/portable/adapt
  -> internal/agent/<agent>
  -> internal/module

internal/agent/claude, internal/agent/copilot, internal/agent/cursor
  -> internal/hookkit
  -> internal/module            (the event packages' Hook types only)
```

The only third-party runtime dependency is the TOML parser, imported by
`cmd/wat/internal/config` alone ([ADR-0002](decisions/0002-toml-dependency.md)).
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

The [`e2e`](../e2e/) package owns public end-to-end coverage: it builds
`cmd/wat`, creates a real `.wat/` project, and exercises CLI commands.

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

Each agent package root holds only its dialect and wire runtime. The events
live in vertical packages, one per native event:

```text
internal/agent/<agent>/hooks/<domain>/<event>/
```

Each event package owns its input, its `Target`, its `Hook` type and, for
result-emitting events, its builders and sealed output;
[AGENTS.md](../AGENTS.md#how-we-build-things-copy-these-not-nearby-code)
names the packages to copy. Wire field clusters that several events of one agent
share live once in that agent's `internal/event`, and shared native concepts in
its `internal/runtime` or `internal/tools`. Native agent packages never share
these types with each other.

### `internal/portable`

The portable package is an adapter layer, not a fourth wire protocol.

Each event package under `internal/portable/<event>` is a vertical slice: its
normalized `Event`, `Result`, `Run` and result builders. `internal/portable/model`
holds only the types several events share, and `internal/portable/adapt` turns a
portable `Run` into a native hook's `Run`. Per-agent adapter packages, owned by
their agents:

```text
internal/agent/{claude,copilot,cursor}/portable
```

map native input to the portable event and the portable result to native
builders, and export one constructor per portable event, for example
`claudeportable.PreTool(run)`, that returns the native hook (a `module.Group` when
the agent has several native events for it) whose `Run` is the portable `Run`
wrapped with `adapt.Emit`. Each agent declares its `module.Manifest`, which says
which portable hooks it adopts and builds them with those constructors.

A module declares a portable hook as the plain `Hook` of the event package, for
example `pretool.Hook{Run: guard}`, and names no agent. `cmd/wat` calls
`module.Resolve` once with the agents' manifests, which replaces each portable
hook by the native hooks of every agent whose manifest adopts it, before the
modules are validated, installed or run. A portable hook no manifest adopts
targets nothing, so `module.Validate` rejects it. Nothing maps events at
invocation time but the native hook itself.

Canonical tool names and typed portable inputs live in
`internal/portable/tools`. Native names are always preserved on `ToolCall.Native`;
normalization must not discard protocol information.

Portable APIs expose only behavior that all three agents can represent
honestly. Agent-specific fields such as Claude session environment or Cursor
prompt blocking remain in the native agent packages.

### `internal/module` and `internal/modules`

`internal/module` defines `Module`, `Check`, `Hook`, `Env`, `Repo` and
`Finding`: the values a module is made of and the sink a check reports
violations to. A check error means it could not check; a violation goes through
`Repo.Fail`. `internal/modules` holds the list of modules compiled into wat,
`All()`, and is the only place a module is added. `wat check` runs the enabled
checks of these modules and `wat hook` runs the hooks of the enabled modules;
`cmd/wat/internal/config` validates `.wat/*.toml` against the list.

A `module.Hook` has its `Targets` and `Invoke`; a module's hooks are active
whenever its config file exists, and a hook has no name or configuration. Every native
event package under `internal/agent/<agent>/hooks` exports `Target()`, the
agent, native event name and payload decoder of its event, an `Event.Target()`
method that returns it, and `type Hook = module.ResultHook[Event, Output]`
(`module.ObserveHook[Event]` for an event the agent reads no response for). The
two generic types implement `module.Hook` once: dispatch decodes a payload once
with the selected `hookkit.Target`'s decoder and calls `Invoke`, which asserts
the event type and runs `Run` with a `module.Env`, the repository root and the
module's checks. A nil `Output` is returned as a nil interface. The event
packages also export package-level builders (`pretooluse.Deny`) so a `Run`
function builds its result without a registrar.

### `internal/hookkit`

`hookkit` is the protocol machinery the native agent packages share. Their
package roots should expose typed concepts, not general-purpose hookkit helpers
merely for convenience.

## Core implementation patterns

### Decode once, encode once

`wat hook` selects the hooks first, so an event nobody enabled is never
decoded: the process drains stdin, warns and exits successfully. Otherwise one
typed event is shared across the selected hooks and their outputs are folded
before a single encode.

This keeps wire policy in one place and avoids invalid combinations produced by
concatenating independent JSON responses.

### Hook-scoped result builders

Hooks do not construct outputs with struct literals. Each result-producing
event package exports builders whose names match that event's legal
responses. Fluent `With*` methods add advanced fields to a builder-produced
value.

Return `nil` for no opinion. Builders may also expose `Noop` on native APIs,
but portable hooks use `nil` because it maps consistently.

### Preserve native information at normalization boundaries

Normalized events carry an `Envelope` with the dialect and native event name.
Tool calls carry both canonical and native names plus raw typed input. When a
native protocol has no portable representation, skip the portable mapping or
document the deliberate downgrade; do not fabricate parity.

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
