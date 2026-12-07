package event

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/tools"
)

// ToolFields holds the Cursor tool invocation wire fields shared by tool
// events. Embed it on events that carry tool_name and tool_input, then call
// BindToolInput from the DecodeEventErr after-callback.
type ToolFields = common.ToolFields[tools.Input, *tools.Input]
