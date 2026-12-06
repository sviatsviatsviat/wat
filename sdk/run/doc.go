// Package run provides the hook process lifecycle and registration inspection
// for wat hook scripts.
// Hook authors build one or more UseHooks registrations on sdk/agnostic or a
// per-agent SDK, then pass them to Serve. Serve merges hooks that share a
// dialect, reads stdin, selects one agent dialect, peeks the event name,
// decodes the payload once, dispatches matching handlers, folds typed Output
// values via Merge/Stop, encodes once, and exits with the appropriate code.
// Inspect returns the same contributed handlers as a native registration
// manifest without invoking them.
//
// Dialect is auto-detected from the payload (and Cursor may also match via
// CURSOR_VERSION) unless --agent is passed on the process argv. Event selection
// peeks hook_event_name unless --event is passed; with --event, missing
// hook_event_name is allowed. Hint vs payload disagreements warn on stderr and
// still use the hint.
//
// # Handler order and merging
//
// Hooks values for the same dialect share one handler list, so a portable and
// a native handler can both receive one native event. For one event, handlers
// run in the order their Hooks values are passed and, within one value, in
// registration order. A nil output adds nothing. Other outputs merge into one
// native response: additive context combines, a replacement field set twice
// keeps the later value and warns on stderr, and a terminal output (a deny or
// block, or continue false) stops later handlers; an ask is not terminal. The
// merged response is encoded once. Each native SDK defines which outputs are
// terminal and its exit codes, so an agent may be stricter than the portable
// subset.
//
// A handler, decode, merge or encode error writes a diagnostic to stderr and
// exits 1. An event with no registered handler warns on stderr and exits 0
// without decoding the payload.
//
// # Registration has no side effects
//
// Registration expressions and package init functions run every time the hook
// binary starts: on each live invocation and wat test, and when wat install
// and wat doctor inspect the registrations. Keep them deterministic and free
// of external side effects, and do runtime work inside handlers.
package run
