# Architecture

`wat` separates native hook protocols, portable policy, process dispatch, and
CLI orchestration. The central design rule is that protocol-specific behavior
stays in its agent SDK while the portable SDK depends on those SDKs and adapts
only their common behavior.

## Decisions

Architectural decisions are recorded in [`decisions/`](decisions/).
[ADR-0001](decisions/0001-built-in-modules.md) moves wat from hook projects
that repositories author to modules compiled into wat; the sections below
describe the current code and are rewritten as that move lands.
`wat check` and the `internal/module` and `internal/modules` packages, with
`cmd/wat/internal/config` and `cmd/wat/internal/checkrun`, were its first step.
`wat hook`, `wat install`, `wat doctor` and `wat init` over the enabled
modules' hooks, which replaced `wat run`, `wat test` and the `.wat/hooks.go`
project, are its second; modules still register hooks through today's
`run.Hooks` values until the SDK is restructured.

## Dependency direction

```text
cmd/wat
  -> sdk/claude, sdk/copilot, sdk/cursor
  -> sdk/run
  -> internal/modules

cmd/wat/internal/config
  -> internal/module
  -> sdk/run
  -> github.com/BurntSushi/toml

internal/modules
  -> internal/module

internal/module
  -> sdk/run

sdk/agnostic
  -> sdk/claude, sdk/copilot, sdk/cursor
  -> sdk/run

sdk/claude, sdk/copilot, sdk/cursor
  -> sdk/run
  -> internal/hookkit

sdk/run
  -> internal/hookkit
```

The only third-party runtime dependency is the TOML parser, imported by
`cmd/wat/internal/config` alone ([ADR-0002](decisions/0002-toml-dependency.md)).
The per-agent SDKs do not import `sdk/agnostic`; reversing that edge would
create both an import cycle and an ownership problem.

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

### `sdk/run`

`run` is the public process boundary. SDK registrars implement `run.Hooks` and
contribute native handlers to a sealed registry.

`Dispatch` performs one dispatch cycle for a given agent and event, decoding
and encoding once and returning the exit code; `wat hook` calls it with the
hooks of the enabled modules. `Serve` is the same cycle for a stand-alone
process that takes the hints from its argv. The package documentation describes
the cycle and the merge order.

`Inspect` follows the same contribution path without invoking handlers and
returns the native dialect/event manifest that `wat install` and `wat doctor`
derive from the enabled modules' hooks. Registration metadata must therefore
never be maintained in a separate CLI table.

### Per-agent SDKs

`sdk/claude`, `sdk/copilot`, and `sdk/cursor` own their complete native wire
contracts:

- event-name and dialect constants;
- typed event payloads and embedded native envelopes;
- typed result builders and sealed outputs;
- output merge, stop, encode, and exit behavior;
- payload detection and codec registration;
- a fluent `UseHooks` registrar.

Public package roots are facades. Most public types are aliases to vertical
event packages, one per native event:

```text
sdk/<agent>/internal/hooks/<domain>/<event>/
```

Each event package owns its input, decoding, registration and, for
result-emitting events, its builder and sealed output;
[AGENTS.md](../AGENTS.md#how-we-build-things-copy-these-not-nearby-code)
names the packages to copy. Wire field clusters that several events of one SDK
share live once in that SDK's `internal/event`, and shared native concepts in its
`internal/event`, `internal/runtime` or `internal/tools`, aliased deliberately
from the package root. Native SDKs never share these types with each other.

Not every decoded event is registerable. The public `UseHooks` methods are the
supported handler surface; decode-only event types serve internal adapters.

### `sdk/agnostic`

The portable SDK is an adapter layer, not a fourth wire protocol.

`sdk/agnostic/internal/model` defines the normalized leaf events and portable
result interfaces. Per-agent adapter packages:

```text
sdk/agnostic/internal/{claude,copilot,cursor}
```

map native input to a normalized event, wrap native result builders behind the
portable interface, and return native outputs. A root `On*` method appends all
supported native registrations to one deferred registrar.

Canonical tool names and typed portable inputs live in
`sdk/agnostic/tools`. Native names are always preserved on `ToolCall.Native`;
normalization must not discard protocol information.

Portable APIs expose only behavior that all three agents can represent
honestly. Agent-specific fields such as Claude session environment or Cursor
prompt blocking remain in the native SDKs.

### `internal/module` and `internal/modules`

`internal/module` defines `Module`, `Check`, `Repo` and `Finding`: the values a
module is made of and the sink a check reports violations to. A check error
means it could not check; a violation goes through `Repo.Fail`.
`internal/modules` holds the list of modules compiled into wat, `All()`, and is
the only place a module is added. `wat check` runs the enabled checks of these
modules and `wat hook` runs their hooks; `cmd/wat/internal/config` validates
`.wat/*.toml` against the list. `Module.Hooks` holds `run.Hooks` values, a
temporary shape that per-event hook types replace.

### `internal/hookkit`

`hookkit` is the module-private protocol machinery the native SDKs share. It
is not an author-facing SDK. Public packages should expose typed concepts,
not leak general-purpose hookkit helpers merely for convenience.

## Core implementation patterns

### Deferred fluent registration

`UseHooks` does not perform runtime work. It queues typed registration
functions. `Contribute` installs them into a registry later. This allows the
same module values to drive both `run.Dispatch` and `run.Inspect`.

### Decode once, encode once

The native codec peeks the event name before decoding. If no handler is
registered, the process exits successfully without decoding that event. When
handlers exist, one typed event is shared across them and their outputs are
folded before a single encode.

This keeps wire policy in one place and avoids invalid combinations produced by
concatenating independent JSON responses.

### Hook-scoped result builders

Handlers do not construct outputs with struct literals. Each result-producing
registration supplies a builder whose methods match that event's legal
responses. Fluent `With*` methods add advanced fields to a builder-produced
value.

Return `nil` for no opinion. Builders may also expose `Noop` on native APIs,
but portable handlers use `nil` because it maps consistently.

### Preserve native information at normalization boundaries

Normalized events carry an `Envelope` with the dialect and native event name.
Tool calls carry both canonical and native names plus raw typed input. When a
native protocol has no portable representation, skip the portable mapping or
document the deliberate downgrade; do not fabricate parity.

## Architectural invariants

- Native SDKs never import `sdk/agnostic`.
- Native wire encoding stays inside the owning SDK.
- `wat install` and `wat doctor` derive registered events from `run.Inspect`
  over the enabled modules' hooks; the CLI keeps no event table of its own.
- The TOML parser is the only third-party runtime dependency and only
  `cmd/wat/internal/config` imports it.
- Checks import no hook or agent packages, so they run the same in CI.
- Portable APIs expose only behavior all three agents can represent.
- Registration and package initialization have no external side effects.
- Merge helpers do not mutate caller-owned maps or slices.
