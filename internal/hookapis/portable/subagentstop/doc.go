// Package subagentstop is the portable SubagentStop hook: a module lists the hook that each agent's manifest builds
// and wat runs it when a subagent finishes, for Claude Code SubagentStop,
// GitHub Copilot SubagentStop and Stop payloads scoped to a subagent, and
// Cursor subagentStop.
//
// Event and Result are those of the stop package: Run receives the normalized
// Event (Envelope, Turn and Subagent) and may keep the subagent working with
// FollowUp. A nil Result means no opinion.
package subagentstop
