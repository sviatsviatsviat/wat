// Package claude is the Claude Code wire package: the identifiers shared by
// its native event packages and the agent's fail-closed exit code. Each native
// event has its own package under hooks/, which defines the decoded Event, its
// Target (the agent, native event name and decoder wat dispatches with), the
// Hook type a module lists, and the builders and Output of the response. A hook
// returns a nil Output when it has no opinion, which writes nothing. Hook
// stdout is encoded internally from Output (sealed; only the event packages
// implement it), usually as JSON. WorktreeCreate is an exception: command
// hooks print a plain path.
//
// The events are SessionStart, SessionEnd, Setup, UserPromptSubmit,
// UserPromptExpansion, PreToolUse, PostToolUse, PostToolUseFailure,
// PostToolBatch, PermissionRequest, PermissionDenied, SubagentStart,
// SubagentStop, TaskCreated, TaskCompleted, TeammateIdle, Stop, StopFailure,
// Notification, MessageDisplay, WorktreeCreate, WorktreeRemove, PreCompact,
// PostCompact, Elicitation, ElicitationResult, InstructionsLoaded,
// ConfigChange, CwdChanged and FileChanged. SessionEnd, StopFailure,
// WorktreeRemove, PostCompact and InstructionsLoaded are observe-only: their
// hooks return only an error.
//
// Blocking policy:
//
//   - Most denies use JSON decision fields (or permissionDecision / action) with
//     SuccessExit (0). Claude only applies JSON on exit 0.
//   - TeammateIdle, TaskCreated, and TaskCompleted Block builders use BlockExit
//     (2); the encoded reason is marked for stderr (Claude ignores stdout on
//     exit 2). WithContinue(false) stops the teammate entirely and is a
//     different control.
//   - Hook errors exit 1. Claude treats exit 1 as fail-open
//     for most events; WorktreeCreate fails on any non-zero exit.
//
// PermissionRequest may carry permission_suggestions; allow responses can
// apply matching updatedPermissions via WithUpdatedPermissions.
//
// Host behavior: https://code.claude.com/docs/en/hooks.md and
// https://code.claude.com/docs/en/hooks-guide.
package claude
