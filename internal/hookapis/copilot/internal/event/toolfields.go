package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/tools"

// ToolFields holds Copilot tool invocation wire fields shared by tool events.
//
// Embed on events that carry tool_name / tool_input, then call BindToolInput
// from the DecodeEvent after-callback.
type ToolFields struct {
	// ToolName is the tool name.
	ToolName string `json:"tool_name"`
	// ToolInput is the typed tool input.
	ToolInput tools.Input `json:"-"`
}

// BindToolInput binds ToolInput from tool_input, erroring when tool_name is
// missing, such as when only camelCase toolName was sent.
func (t *ToolFields) BindToolInput(raw []byte) error {
	return t.ToolInput.BindPayload(t.ToolName, raw, "tool_input", "tool_name is required (use snake_case tool_name/tool_input; camelCase toolName/toolArgs are unsupported)")
}

// NativeToolName returns the tool name.
func (t ToolFields) NativeToolName() string {
	return t.ToolName
}

// Input returns tool input.
func (t ToolFields) Input() tools.Input {
	return t.ToolInput
}
