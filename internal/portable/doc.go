// Package portable provides a unified hook event model for Claude Code,
// GitHub Copilot, and Cursor. It defines typed portable events, hook-response
// result types and one Hook per event that maps the native events of each agent
// to them. Canonical tool names and typed tool-input helpers live in
// internal/portable/tools. The Agent field on each normalized event is a plain
// string matching each per-agent SDK Dialect constant (claude.Dialect, ...).
//
// It depends on the per-agent packages; those packages remain usable
// without it. Agent-only capabilities (BlockPrompt, Env, HaltSession, and
// others) belong in internal/agent/claude, internal/agent/copilot, and
// internal/agent/cursor, and portable and native hooks can be listed in the
// same module.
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
// A Hook targets the native events listed under Native events below, maps the
// decoded native event to the portable Event, runs Run and maps its Result to
// the native output of that event, so the agent downgrades listed below apply
// to it as well. The types the events share (Envelope, ToolCall, ToolResult,
// Lifecycle, TurnEnd, Subagent and CompactInfo) are aliased in this package.
//
// # Native events
//
// Each package's Hook targets these native events (Claude; Copilot; Cursor) and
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
// agent's own in Native; compare Name against the internal/portable/tools constants.
// On Claude and Copilot, check Turn.StopHookActive before another FollowUp;
// Cursor reports Turn.LoopCount instead.
package portable
