// Package portable provides a unified hook event model for Claude Code,
// GitHub Copilot, and Cursor. It defines typed portable events, hook-response
// result types and the way to adopt them. The agents map their native events to
// these types in internal/hookapis/{claude,copilot,cursor}/portable. Canonical tool names and typed tool-input helpers live in
// internal/hookapis/portable/tools. The Agent field on each normalized event is a plain
// string matching each per-agent SDK Dialect constant (claude.Dialect, ...).
//
// It imports no agent package: each agent owns its adapter. Agent-only capabilities (BlockPrompt, Env, HaltSession, and
// others) belong in internal/hookapis/claude, internal/hookapis/copilot, and
// internal/hookapis/cursor, and portable and native hooks can be listed in the
// same module.
//
// # Portable hooks
//
// A module declares a portable hook as the Hook of an event package, next to
// native hooks, and names no agent. Each agent supplies its constructors to
// Manifest, and cmd/wat resolves the module's hooks with those manifests
// (modules.Resolve), registering each for every agent that supports the event; wat then decodes each payload with the matching native Target and calls
// Invoke:
//
//	pretool.Hook{Run: guard}
//
//	func guard(ctx context.Context, env common.Env, e pretool.Event) (*pretool.Result, error) {
//		return pretool.Deny("reason").WithUpdatedInput(m), nil // nil for no opinion
//	}
//
// The packages are sessionstart, sessionend, userprompt, pretool, posttool,
// posttoolfailure, subagentstart, subagentstop, stop and precompact. Each
// defines Event, Run and, for events whose agents read a response, Result with
// package-level builders and fluent With* methods that return a modified copy.
// Each agent's manifest builds one native hook per native event listed under
// Native events below, each with a Run that maps the decoded native event to the
// portable Event, calls the portable Run and maps its Result to the native output
// of that event, so the agent downgrades listed below apply to it as well. The types the events share (Envelope, ToolCall, ToolResult,
// Lifecycle, TurnEnd, Subagent and CompactInfo) are aliased in this package.
//
// # Native events
//
// The hooks the agents build for each event target these native events (Claude; Copilot; Cursor) and
// exposes these result builders:
//
//   - SessionStart: SessionStart; SessionStart; sessionStart. Context.
//   - SessionEnd: SessionEnd; SessionEnd; sessionEnd. Observe-only.
//   - UserPrompt: UserPromptSubmit; UserPromptSubmit; beforeSubmitPrompt.
//     Observe-only.
//   - PreTool: PreToolUse; PreToolUse; preToolUse, beforeShellExecution,
//     beforeMCPExecution and beforeReadFile. Allow, Deny, Ask, and
//     WithUpdatedInput.
//   - PostTool: PostToolUse; PostToolUse; postToolUse, afterMCPExecution and
//     afterFileEdit. Context and WithUpdatedOutput.
//   - PostToolFailure: PostToolUseFailure; PostToolUseFailure;
//     postToolUseFailure. Context.
//   - SubagentStart: SubagentStart; SubagentStart; subagentStart.
//     Observe-only.
//   - SubagentStop: SubagentStop; SubagentStop and a Stop scoped to a
//     subagent; subagentStop. FollowUp.
//   - Stop: Stop; a Stop of the main agent; stop. FollowUp.
//   - PreCompact: PreCompact; PreCompact; preCompact. Observe-only.
//
// The result builders expose only what all three agents can represent, and an
// agent may still ignore a result: Cursor does not enforce Ask on preToolUse,
// emits updated input only for preToolUse, and discards results on its
// observe-only afterMCPExecution, afterFileEdit and postToolUseFailure events.
// Each native SDK's package documentation describes its agent's behavior and
// links the agent's hook documentation.
//
// # Events and results
//
// A Run function receives a normalized typed event and returns a result built
// with the package-level builders; a nil result means no opinion and writes
// nothing. Advanced fields use fluent With* methods on a built result (for
// example WithUpdatedInput).
//
// Events carry an envelope with the agent and the native event name, and
// kind-specific detail in optional pointers (Tool and Result, Life, Turn and
// Subagent, Compact, Prompt), because not every agent supplies every detail:
// nil-check them. ToolCall keeps the canonical tool name in Name and the
// agent's own in Native; compare Name against the internal/hookapis/portable/tools constants.
// On Claude and Copilot, check Turn.StopHookActive before another FollowUp;
// Cursor reports Turn.LoopCount instead.
package portable
