// Package portable is the hook model that Claude Code, GitHub Copilot and
// Cursor share. Each agent maps it in
// internal/hookapis/{claude,copilot,cursor}/portable, and it imports no agent
// package. Agent-only capabilities belong in the agent's native packages;
// portable and native hooks can be listed in the same module.
//
// # Portable hooks
//
// A module declares the Hook of pretool, subagentstop or stop, and names no
// agent. Registering the module adopts it for every agent that supports the
// event:
//
//	pretool.Hook{Run: guard}
//
//	func guard(ctx context.Context, env common.Env, e pretool.Event) (*pretool.Result, error) {
//		return pretool.Ask("reason"), nil // nil for no opinion
//	}
//
// Each agent's Adapter builds one native hook per native event, so the
// downgrades each event package documents apply.
//
// # Native events
//
// The native events of each portable event (Claude; Copilot; Cursor), and its
// result builder:
//
//   - PreTool: PreToolUse; PreToolUse; preToolUse, beforeShellExecution,
//     beforeMCPExecution and beforeReadFile. Ask.
//   - SubagentStop: SubagentStop; SubagentStop and a Stop scoped to a
//     subagent; subagentStop. stop.FollowUp.
//   - Stop: Stop; a Stop of the main agent; stop. FollowUp.
//
// Builders expose only what all three agents can represent.
//
// # Events and results
//
// A nil result means no opinion and writes nothing. Not every agent supplies
// every detail, so nil-check an Event's Tool, Turn and Subagent. Compare
// ToolCall.Name with the constants of internal/hookapis/portable/tools; Native
// keeps the agent's own tool name.
package portable
