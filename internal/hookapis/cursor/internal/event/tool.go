package event

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/tools"
)

// ToolFields holds Cursor tool invocation wire fields shared by tool events.
//
// Embed on events that carry tool_name / tool_input (and tool_use_id when
// present), then call BindToolInput from the DecodeEventErr after-callback.
type ToolFields struct {
	// ToolName is the tool name.
	ToolName string `json:"tool_name"`
	// ToolInput is the typed tool input for ToolName.
	ToolInput tools.Input `json:"-"`
	// ToolUseID is the tool use identifier when present on the wire.
	ToolUseID string `json:"tool_use_id"`
}

// TimedToolFields holds the tool and duration fields sent together after a
// Cursor tool finishes. Omitted duration remains distinguishable from zero.
type TimedToolFields struct {
	ToolFields
	DurationFields
}

// BindTimedTool binds the tool input and records whether duration is present.
// A missing tool name fails the decode.
func (t *TimedToolFields) BindTimedTool(raw []byte) error {
	if err := t.BindToolInput(raw); err != nil {
		return err
	}
	t.CaptureDurationPresent(raw)
	return nil
}

// BindToolInput binds ToolInput from the tool_input object field on raw JSON.
// Call from the DecodeEventErr after-callback.
// It returns an error when tool_name is missing, because the tool input
// cannot be bound to an unnamed tool and the SDK never panics on a payload.
func (t *ToolFields) BindToolInput(raw []byte) error {
	return t.ToolInput.BindPayload(t.ToolName, raw, "tool_input", "tool_name is required")
}
