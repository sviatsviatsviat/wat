// Package claude is the Claude Code hook SDK. wat's built-in modules register
// typed handlers with UseHooks and list the chain in their Hooks; wat hook
// passes the chains of the enabled modules to run.Dispatch from
// github.com/sviatsviatsviat/wat/internal/run.
//
// Handlers build responses with hook-scoped *Results builders (and With* for
// advanced fields). A nil return is a silent no-op. Hook stdout is encoded
// internally from Output (sealed; only this package implements it), usually as
// JSON. WorktreeCreate is an exception: command hooks print a plain path.
//
// # Registration
//
// UseHooks returns a registrar whose methods are named after the Claude Code
// events they register: SessionStart, SessionEnd, Setup, UserPromptSubmit,
// UserPromptExpansion, PreToolUse, PostToolUse, PostToolUseFailure,
// PostToolBatch, PermissionRequest, PermissionDenied, SubagentStart,
// SubagentStop, TaskCreated, TaskCompleted, TeammateIdle, Stop, StopFailure,
// Notification, MessageDisplay, WorktreeCreate, WorktreeRemove, PreCompact,
// PostCompact, Elicitation, ElicitationResult, InstructionsLoaded,
// ConfigChange, CwdChanged and FileChanged. SessionEnd, StopFailure,
// WorktreeRemove, PostCompact and InstructionsLoaded are observe-only: their
// handlers return only an error. The package also exports decode types for
// events it does not register.
//
// Blocking policy:
//
//   - Most denies use JSON decision fields (or permissionDecision / action) with
//     SuccessExit (0). Claude only applies JSON on exit 0.
//   - TeammateIdle, TaskCreated, and TaskCompleted Block builders use BlockExit
//     (2); the encoded reason is marked for stderr (Claude ignores stdout on
//     exit 2). WithContinue(false) stops the teammate entirely and is a
//     different control.
//   - Handler errors use HandlerErrorExit (1). Claude treats exit 1 as fail-open
//     for most events; WorktreeCreate fails on any non-zero exit.
//
// Tool input on PreToolUse and related events is typed as [Input] with AsBash,
// AsWrite, and related accessors (and Tool* name constants) in this package.
//
// PermissionRequest may carry permission_suggestions; allow responses can
// apply matching updatedPermissions via WithUpdatedPermissions using
// [PermissionUpdate] entries.
//
// Host behavior: https://code.claude.com/docs/en/hooks.md and
// https://code.claude.com/docs/en/hooks-guide.
//
// See ExampleUseHooks in example_test.go for a minimal handler.
package claude
