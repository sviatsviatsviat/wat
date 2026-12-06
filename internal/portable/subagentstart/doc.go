// Package subagentstart is the portable SubagentStart hook: a module lists the hook that each agent's manifest builds and wat runs
// it for Claude Code SubagentStart, GitHub Copilot SubagentStart and Cursor subagentStart.
//
// The hook observes only. Run receives the normalized Event (Envelope and Subagent)
// and returns an error when it failed; the agents read no response to
// a subagent starting, so there is no Result.
package subagentstart
