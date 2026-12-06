// Package run provides the hook process lifecycle and registration inspection
// for the handlers that wat's built-in modules register.
// A module builds one or more UseHooks registrations on internal/hook or a
// per-agent SDK. wat hook passes the registrations of the enabled modules to
// Dispatch, which merges hooks that share a dialect, reads the payload,
// selects the dialect and event it was told to, decodes the payload once,
// dispatches matching handlers, folds typed Output values via Merge/Stop,
// encodes once, and returns the exit code. wat install and wat doctor call
// Inspect to learn the registered native events without invoking any handler.
//
// Dispatch takes the agent and event as arguments and they select the dialect
// and event; the payload is still detected and peeked, but only to warn on
// stderr when it names a different dialect or event, and the arguments still
// win. Serve, which reads the same
// hints from the process argv and otherwise detects the dialect and peeks
// hook_event_name (Cursor may also match via CURSOR_VERSION), is the
// stand-alone entry that exits the process.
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
// exits 1. An event, or an agent, with no registered handler warns on stderr
// and exits 0 without decoding the payload.
//
// # Registration has no side effects
//
// Module registration expressions run every time wat starts a command that
// reads the hooks: on each wat hook invocation, and when wat install and
// wat doctor inspect the registrations. Keep them deterministic and free of
// external side effects, and do runtime work inside handlers.
package run
