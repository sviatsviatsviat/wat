package common

// ToolFields holds the tool fields Claude Code and Cursor send identically. An
// agent aliases an instantiation and calls BindToolInput after decoding.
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

// BindToolInput binds ToolInput from raw's tool_input. A missing tool_name is
// an error, since the input cannot be bound.
func (t *ToolFields[I, P]) BindToolInput(raw []byte) error {
	return P(&t.ToolInput).BindPayload(t.ToolName, raw, "tool_input", "tool_name is required")
}
