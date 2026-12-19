// Package portable is the hook model that Claude Code, GitHub Copilot and
// Cursor share: it exposes only what all three can represent.
//
// # Native events
//
// The native events of each portable event (Claude; Copilot; Cursor), and its
// result builder:
//
//   - PreTool: PreToolUse; PreToolUse; preToolUse, beforeShellExecution,
//     beforeMCPExecution and beforeReadFile. Ask.
//   - PostTool: PostToolUse; PostToolUse; postToolUse. Inform.
//   - SubagentStop: SubagentStop; SubagentStop and a Stop scoped to a
//     subagent; subagentStop. FollowUp.
//   - Stop: Stop; a Stop of the main agent; stop. FollowUp.
package portable
