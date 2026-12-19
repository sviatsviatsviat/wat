package portablecursor

import (
	"github.com/sviatsviatsviat/wat/internal/agents/cursor"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func mapPostToolUse(e cursor.PostToolUseEvent) *portable.PostToolEvent {
	return toolEvent[portable.PostToolEvent](e.Envelope, cursor.PostToolUse.Target(), e.ToolFields)
}
