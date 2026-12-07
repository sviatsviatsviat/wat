package model

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
)

// ToolCall describes the tool invocation a PreTool event refers to.
type ToolCall struct {
	// Name is the normalized tool name (bash, edit, write, read, glob, grep, task, web_fetch, ...).
	Name string
	// Native is the exact original tool name (Bash vs bash vs Shell).
	Native string
	// Input is the typed tool input for this call.
	Input tools.Input
	// ID is the tool_use_id or tool call id when available.
	ID string
	// Shell is the command string for shell execution tools when available.
	Shell string
	// MCP is true when the call targets an MCP server tool.
	MCP bool
}

// NewToolCall builds a ToolCall from native tool metadata and extracts a shell
// command when the tool is a shell execution.
func NewToolCall(native string, input json.RawMessage, id string) *ToolCall {
	name, mcp := common.NormalizeToolName(native)
	tc := &ToolCall{
		Input:  tools.NewInput(name, input),
		Name:   name,
		Native: native,
		ID:     id,
		MCP:    mcp,
	}
	if name == tools.ToolBash {
		tc.Shell = common.ExtractShellCommand(input)
	}
	return tc
}
