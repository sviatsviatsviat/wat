// Package cursor is the Cursor hook SDK. wat's built-in modules register
// typed handlers with UseHooks and list the chain in their Hooks; wat hook
// passes the chains of the enabled modules to run.Dispatch from
// github.com/sviatsviatsviat/wat/internal/run.
//
// # Registration
//
// UseHooks returns a registrar whose methods are named after the Cursor events
// they register: SessionStart, SessionEnd, WorkspaceOpen, BeforeSubmitPrompt,
// PreToolUse, PostToolUse, PostToolUseFailure, BeforeShellExecution,
// AfterShellExecution, BeforeMCPExecution, AfterMCPExecution, BeforeReadFile,
// AfterFileEdit, BeforeTabFileRead, AfterTabFileEdit, SubagentStart,
// SubagentStop, Stop, AfterAgentResponse, AfterAgentThought and PreCompact.
// SessionEnd, PostToolUseFailure, AfterShellExecution, AfterMCPExecution,
// AfterFileEdit, AfterTabFileEdit, AfterAgentResponse and AfterAgentThought are
// observe-only: their handlers return only an error.
//
// Permission-gating events typically return exit code 2 on deny. SubagentStart,
// BeforeReadFile, and BeforeTabFileRead deny use exit 0 with permission JSON so
// Cursor applies the schema field. BeforeReadFile uses user_message (no ask or
// agent_message). BeforeTabFileRead encodes allow|deny only (no ask or message
// fields). BeforeShellExecution and BeforeMCPExecution enforce permission ask
// (user approval); PreToolUseResults.Ask encodes ask but Cursor does not enforce
// it today (prefer Allow or Deny); SubagentStart and BeforeReadFile expose
// SoftDeny (same encoding as Deny) instead of Ask. BeforeSubmitPrompt blocks
// with continue:false and exit 0 (not exit 2); its hooks.json matcher value is
// UserPromptSubmit. Handler errors exit 1 under Cursor's default fail-open
// policy; for security-critical BeforeMCPExecution gates, set failClosed: true
// in hooks.json so crash/timeout/invalid JSON blocks the tool.
// BeforeMCPExecution is deferred / not available for cloud agents. Hook stdout
// JSON is encoded internally from Output (sealed; only this package implements
// it). Payloads must include hook_event_name on the wire.
//
// AfterShellExecution, AfterMCPExecution, AfterFileEdit, and PostToolUseFailure
// are observe-only (Cursor Hooks docs list no consumed output fields). Rewrite
// MCP tool output with PostToolUse. Cloud agents do not load MCP hooks.
//
// Live subagentStart payloads may use automatic model sentinels
// ("", "auto", "default", "inherit") and kebab-case subagent_type values;
// see field godoc on SubagentStart.
//
// Tool input on PreToolUse and related events is typed as [Input] with AsShell,
// AsRead, and related accessors (and Tool* name constants) in this package.
//
// Host behavior: https://cursor.com/docs/hooks.
//
// See ExampleUseHooks in example_test.go for a runnable example.
package cursor
