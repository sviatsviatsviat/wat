// Package claude is the Claude Code wire package: the identifiers shared by
// its native event packages and the agent's fail-closed exit code. Each native
// event that wat handles has its own package under hooks/, which defines the
// decoded Event with the fields wat reads and, for an event whose hooks answer,
// the builders and Output of the response. A hook returns a nil Output when it
// has no opinion, which writes nothing. Hook stdout is encoded internally from
// Output, as JSON.
//
// The events are SessionStart, SessionEnd, UserPromptSubmit, PreToolUse,
// PostToolUse, PostToolUseFailure, SubagentStart, SubagentStop, Stop and
// PreCompact. wat answers SessionStart, PreToolUse, PostToolUse,
// PostToolUseFailure, SubagentStop and Stop; its hooks only observe the others.
//
// Blocking policy:
//
//   - Denies use JSON decision fields (or permissionDecision) with SuccessExit
//     (0). Claude only applies JSON on exit 0.
//   - Hook errors exit 1. Claude treats exit 1 as fail-open for these events.
//
// Host behavior: https://code.claude.com/docs/en/hooks.md and
// https://code.claude.com/docs/en/hooks-guide.
package claude
