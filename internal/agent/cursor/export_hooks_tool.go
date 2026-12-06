package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/hooks/tool/afterfileedit"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/hooks/tool/aftermcpexecution"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/hooks/tool/aftershellexecution"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/hooks/tool/aftertabfileedit"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/hooks/tool/beforemcpexecution"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/hooks/tool/beforereadfile"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/hooks/tool/beforeshellexecution"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/hooks/tool/beforetabfileread"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/hooks/tool/pretooluse"
)

// PreToolUse is the preToolUse hook event.
type PreToolUse = pretooluse.Event

// PreToolUseResults is the hook-scoped response builder for PreToolUse.
// Ask is accepted by Cursor's schema but not enforced for preToolUse today.
type PreToolUseResults = pretooluse.Results

// PostToolUse is the postToolUse hook event.
type PostToolUse = posttooluse.Event

// PostToolUseFailure is the postToolUseFailure hook event.
// Handlers are observe-only; Cursor Hooks docs list no output fields.
type PostToolUseFailure = posttoolusefailure.Event

// BeforeShellExecution is the beforeShellExecution hook event.
// Cursor enforces permission allow, deny, and ask on this event (ask is real,
// unlike preToolUse or subagentStart). Deny defaults to agent_message with exit 2.
type BeforeShellExecution = beforeshellexecution.Event

// AfterShellExecution is the afterShellExecution hook event.
//
// Cursor Hooks docs document input only; registration is observe-only.
type AfterShellExecution = aftershellexecution.Event

// BeforeMCPExecution is the beforeMCPExecution hook event.
// Wire payloads include tool_name and tool_input plus either url (remote) or
// command (stdio). Prefer failClosed: true in hooks.json for security-critical
// MCP gates; this event is deferred / not available for cloud agents.
type BeforeMCPExecution = beforemcpexecution.Event

// AfterMCPExecution is the afterMCPExecution hook event.
// Cursor documents no output fields; registration is observe-only. Cloud agents
// do not load MCP hooks. Use PostToolUse to rewrite MCP tool output.
type AfterMCPExecution = aftermcpexecution.Event

// BeforeReadFile is the beforeReadFile hook event.
type BeforeReadFile = beforereadfile.Event

// BeforeReadFileResults is the hook-scoped response builder for BeforeReadFile.
// Deny and SoftDeny write user_message and exit 0 (Cursor's beforeReadFile
// schema has no ask value).
type BeforeReadFileResults = beforereadfile.Results

// AfterFileEdit is the afterFileEdit hook event.
// Cursor documents no output fields; registration is observe-only.
type AfterFileEdit = afterfileedit.Event

// BeforeTabFileRead is the beforeTabFileRead hook event (Tab completions only).
type BeforeTabFileRead = beforetabfileread.Event

// BeforeTabFileReadResults is the hook-scoped response builder for BeforeTabFileRead.
// Cursor accepts permission allow|deny only; there is no ask or message field.
type BeforeTabFileReadResults = beforetabfileread.Results

// AfterTabFileEdit is the afterTabFileEdit hook event.
type AfterTabFileEdit = aftertabfileedit.Event
