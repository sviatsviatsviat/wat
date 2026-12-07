package common

// ToolFields holds the tool invocation wire fields that Claude Code and Cursor
// send identically: tool_name, tool_input and tool_use_id. I is the agent's
// typed tool input and P its pointer, which binds the raw input.
//
// An agent aliases one instantiation in its internal/event package, embeds it
// on its tool events and calls BindToolInput from the decode after-callback.
type ToolFields[I any, P interface {
	*I
	BindPayload(tool string, raw []byte, field string, missingName string) error
}] struct {
	// ToolName is the native tool name.
	ToolName string `json:"tool_name"`
	// ToolInput is the typed tool input for ToolName.
	ToolInput I `json:"-"`
	// ToolUseID is the tool use identifier; empty when the payload omits it.
	ToolUseID string `json:"tool_use_id"`
}

// BindToolInput binds ToolInput from the tool_input object field on raw JSON.
// It returns an error when tool_name is missing, because the tool input
// cannot be bound to an unnamed tool and the SDK never panics on a payload.
func (t *ToolFields[I, P]) BindToolInput(raw []byte) error {
	return P(&t.ToolInput).BindPayload(t.ToolName, raw, "tool_input", "tool_name is required")
}
