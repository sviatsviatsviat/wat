// Package sessionend is the portable SessionEnd hook: a module lists the hook that each agent's manifest builds and wat runs
// it for Claude Code SessionEnd, GitHub Copilot SessionEnd and Cursor sessionEnd.
//
// The hook observes only. Run receives the normalized Event (Envelope and Life (Reason; Background on Cursor))
// and returns an error when it failed; the agents read no response to
// a session ending, so there is no Result.
package sessionend
