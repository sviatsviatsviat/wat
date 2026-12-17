package event

import (
	"github.com/sviatsviatsviat/wat/internal/agents/claude/tools"
	"github.com/sviatsviatsviat/wat/internal/agents/common"
)

// ToolFields holds the Claude Code tool invocation wire fields shared by tool
// events. Embed it on events that carry tool_name and tool_input.
type ToolFields = common.ToolFields[tools.Input, *tools.Input]
