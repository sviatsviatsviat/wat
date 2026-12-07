// Package cursor is the Cursor wire package: the identifiers shared by its
// native event packages and the agent's fail-closed exit code. Each native
// event that wat handles has its own package under hooks/, which defines the
// decoded Event with the fields wat reads and, for an event whose hooks answer,
// its Output. Shared permission builders live in this package. A hook returns a
// nil Output when it has no opinion, which writes nothing.
//
// The events are SessionStart, SessionEnd, BeforeSubmitPrompt, PreToolUse,
// PostToolUse, PostToolUseFailure, BeforeShellExecution, BeforeMCPExecution,
// AfterMCPExecution, BeforeReadFile, AfterFileEdit, SubagentStart,
// SubagentStop, Stop and PreCompact.
//
// Permission-gating events typically return exit code 2 on deny. SubagentStart
// and BeforeReadFile deny use exit 0 with permission JSON so Cursor applies the
// schema field. BeforeReadFile uses user_message (no ask or agent_message).
// BeforeShellExecution and BeforeMCPExecution enforce permission ask (user
// approval); preToolUse accepts permission ask without enforcing it. Use
// DenyPermissionWithUserMessage for beforeReadFile. In hooks.json, a
// BeforeSubmitPrompt matcher is matched against the value UserPromptSubmit.
// Hook errors exit 1 under Cursor's default fail-open policy; for
// security-critical BeforeMCPExecution gates, set failClosed: true in
// hooks.json so crash/timeout/invalid JSON blocks the tool.
// BeforeMCPExecution is deferred / not available for cloud agents. Hook stdout
// JSON is encoded internally from Output. Payloads must include
// hook_event_name on the wire.
//
// AfterMCPExecution, AfterFileEdit, and PostToolUseFailure are observe-only
// (Cursor Hooks docs list no consumed output fields). Rewrite MCP tool output
// with PostToolUse. Cloud agents do not load MCP hooks.
//
// Live subagentStart payloads may use automatic model sentinels
// ("", "auto", "default", "inherit") and kebab-case subagent_type values;
// see field godoc on the subagentstart Event.
//
// Host behavior: https://cursor.com/docs/hooks.
package cursor
