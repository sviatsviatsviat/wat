// Package subagentstop is the portable SubagentStop hook: a module lists the hook that each agent's manifest builds
// and wat runs it when a subagent finishes, for Claude Code SubagentStop,
// GitHub Copilot SubagentStop and Stop payloads scoped to a subagent, and
// Cursor subagentStop.
//
// Run receives the Event of the stop package (Envelope, Turn and Subagent) and
// may keep the subagent working with stop.FollowUp. A nil Result means no
// opinion.
package subagentstop
