// Package stop is the portable Stop hook: a module lists the hook that each agent's manifest builds and wat runs it
// when the main agent finishes a turn, for Claude Code Stop, GitHub Copilot
// Stop and Cursor stop.
//
// Run receives the normalized Event (Envelope and Turn) and may keep the agent
// working with FollowUp. A nil Result means no opinion. On Claude and Copilot,
// check Turn.StopHookActive before another FollowUp; Cursor reports
// Turn.LoopCount instead. A Copilot Stop scoped to a subagent is not delivered
// here but to the subagentstop package.
package stop
