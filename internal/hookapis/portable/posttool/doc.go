// Package posttool is the portable PostTool hook: a module lists the hook that each agent's manifest builds and
// wat runs it after a tool call, for Claude Code PostToolUse, GitHub Copilot
// PostToolUse and Cursor postToolUse, afterMCPExecution and afterFileEdit.
//
// Run receives the normalized Event (Envelope, Tool and Result) and may
// inject context with Context and replace the tool's output with
// Result.WithUpdatedOutput. A nil Result means no opinion.
//
// Cursor documents no output for afterMCPExecution and afterFileEdit, so a
// Result is discarded there and the hook only observes; it can rewrite the
// output of MCP tools only through postToolUse.
package posttool
