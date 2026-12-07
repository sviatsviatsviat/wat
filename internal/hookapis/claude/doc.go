// Package claude is the Claude Code wire package: the identifiers shared by
// its native event packages and the agent's fail-closed exit code. Each native
// event that wat handles has its own package under hooks/, which defines the
// decoded Event with the fields wat reads and, for an event whose hooks answer,
// the builders and Output of the response. A hook returns a nil Output when it
// has no opinion, which writes nothing. Hook stdout is encoded internally from
// Output, as JSON.
//
// The events are PreToolUse, SubagentStop and Stop.
//
// Responses exit with SuccessExit (0): Claude only applies JSON on exit 0.
// Hook errors exit 1, which Claude treats as fail-open for these events.
//
// Host behavior: https://code.claude.com/docs/en/hooks.md and
// https://code.claude.com/docs/en/hooks-guide.
package claude
