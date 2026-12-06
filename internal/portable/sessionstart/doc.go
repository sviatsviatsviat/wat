// Package sessionstart is the portable SessionStart hook: a module lists the hook that each agent's manifest builds and wat runs it for Claude Code SessionStart, GitHub Copilot
// SessionStart and Cursor sessionStart.
//
// Run receives the normalized Event (Envelope and Life) and may inject context
// into the new session with Context. A nil Result means no opinion.
package sessionstart
