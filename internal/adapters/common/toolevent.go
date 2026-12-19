package common

import (
	agentcommon "github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

// ToolEventType is a portable event of a tool call. Its types hold the same
// fields.
type ToolEventType interface {
	portable.PreToolEvent | portable.PostToolEvent
}

// ToolEvent returns the portable event E of a tool call, with env and tool.
func ToolEvent[E ToolEventType](env portable.Envelope, tool *portable.ToolCall) *E {
	e := E(portable.PreToolEvent{Envelope: env, Tool: tool})
	return &e
}

// ToolCall returns the portable tool call of the tool fields that Claude Code
// and Cursor send identically.
func ToolCall(f agentcommon.ToolFields[agentcommon.Input, *agentcommon.Input]) *portable.ToolCall {
	return portable.NewToolCall(f.ToolName, f.ToolInput.Raw(), f.ToolUseID)
}
