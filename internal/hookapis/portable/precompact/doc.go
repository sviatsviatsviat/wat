// Package precompact is the portable PreCompact hook: a module lists the hook that each agent's manifest builds and wat runs
// it for Claude Code PreCompact, GitHub Copilot PreCompact and Cursor preCompact.
//
// The hook observes only. Run receives the normalized Event (Envelope and Compact (Trigger; CustomInstructions where the agent supplies it))
// and returns an error when it failed; the agents read no response to
// context compaction about to run, so there is no Result.
package precompact
