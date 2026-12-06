package event

import (
	"errors"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/tools"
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

// BindToolInput binds ToolInput from the tool_input object field on raw JSON.
// Call from the DecodeEventErr after-callback.
// It returns an error when tool_name is missing, because the tool input
// cannot be bound to an unnamed tool and the SDK never panics on a payload.
func (t *ToolFields) BindToolInput(raw []byte) error {
	if strings.TrimSpace(t.ToolName) == "" {
		return errors.New("tool_name is required")
	}
	t.ToolInput = tools.NewInputFromPayload(t.ToolName, raw, "tool_input")
	return nil
}
