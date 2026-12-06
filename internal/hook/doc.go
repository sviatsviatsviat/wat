// Package hook provides a unified hook event model for Claude Code,
// GitHub Copilot, and Cursor. It defines typed events and hook-response result
// types, and UseHooks registration that fans out adapter handlers onto each
// agent SDK. Canonical tool names and typed tool-input helpers live in
// internal/hook/tools. The Agent field on each normalized event is a plain
// string matching each per-agent SDK Dialect constant (claude.Dialect, …).
//
// It depends on the per-agent packages; those packages remain usable
// without it. Agent-only capabilities (BlockPrompt, Env, HaltSession, and
// others) belong in internal/agent/claude, internal/agent/copilot, and
// internal/agent/cursor, and portable and native registrations can be passed to
// run.Dispatch together.
//
// # Portable hooks
//
// A module lists a portable hook as the Hook of one event package, next to
// native hooks, and wat decodes each payload with the matching native Target and
// calls Invoke:
//
//	pretool.Hook{Name: "guard", Summary: "...", Run: guard}
//
//	func guard(ctx context.Context, env module.Env, e pretool.Event) (*pretool.Result, error) {
//		return pretool.Deny("reason").WithUpdatedInput(m), nil // nil for no opinion
//	}
//
// The packages are sessionstart, sessionend, userprompt, pretool, posttool,
// posttoolfailure, subagentstart, subagentstop, stop and precompact. Each
// defines Event, Hook and, for events whose agents read a response, Result with
// package-level builders and fluent With* methods that return a modified copy.
// A Hook targets the native events listed under Registration below, maps the
// decoded native event to the portable Event, runs Run and maps its Result to
// the native output of that event, so the agent downgrades listed below apply
// to it as well. The types the events share (Envelope, ToolCall, ToolResult,
// Lifecycle, TurnEnd, Subagent and CompactInfo) are aliased in this package.
//
// # Registration
//
// This is the registration path that Hook replaces.
//
// UseHooks returns a fluent registrar; chain its On* methods and list the chain
// in a module's Hooks, which wat hook passes to run.Dispatch from
// github.com/sviatsviatsviat/wat/internal/run. Each method
// installs these native events (Claude; Copilot; Cursor) and gives its handler
// these result builders:
//
//   - OnSessionStart: SessionStart; SessionStart; sessionStart. Context.
//   - OnSessionEnd: SessionEnd; SessionEnd; sessionEnd. Observe-only.
//   - OnUserPrompt: UserPromptSubmit; UserPromptSubmit; beforeSubmitPrompt.
//     Observe-only.
//   - OnPreTool: PreToolUse; PreToolUse; preToolUse, beforeShellExecution,
//     beforeMCPExecution and beforeReadFile. Allow, Deny, Ask, and
//     WithUpdatedInput.
//   - OnPostTool: PostToolUse; PostToolUse; postToolUse, afterMCPExecution and
//     afterFileEdit. Context and WithUpdatedOutput.
//   - OnPostToolFailure: PostToolUseFailure; PostToolUseFailure;
//     postToolUseFailure. Context.
//   - OnSubagentStart: SubagentStart; SubagentStart; subagentStart.
//     Observe-only.
//   - OnSubagentStop: SubagentStop; SubagentStop and a Stop scoped to a
//     subagent; subagentStop. FollowUp.
//   - OnStop: Stop; a Stop of the main agent; stop. FollowUp.
//   - OnPreCompact: PreCompact; PreCompact; preCompact. Observe-only.
//
// The result builders expose only what all three agents can represent, and an
// agent may still ignore a result: Cursor does not enforce Ask on preToolUse,
// emits updated input only for preToolUse, and discards results on its
// observe-only afterMCPExecution, afterFileEdit and postToolUseFailure events.
// Each native SDK's package documentation describes its agent's behavior and
// links the agent's hook documentation.
//
// # Handlers and results
//
// Hook handlers receive a normalized typed event (PreToolEvent, PostToolEvent,
// and others) plus a hook-scoped result builder that wraps the native agent's
// Results. A nil result means no opinion and writes nothing. Build results only
// with the builder a handler receives: adapters reject results they did not
// build, so do not implement the result interfaces or reuse another handler's
// result. Advanced fields use fluent With* methods on a built result (for
// example WithUpdatedInput).
//
// Events carry an envelope with the agent and the native event name, and
// kind-specific detail in optional pointers (Tool and Result, Life, Turn and
// Subagent, Compact, Prompt), because not every agent supplies every detail:
// nil-check them. ToolCall keeps the canonical tool name in Name and the
// agent's own in Native; compare Name against the internal/hook/tools constants.
// On Claude and Copilot, check Turn.StopHookActive before another FollowUp;
// Cursor reports Turn.LoopCount instead.
package hook
