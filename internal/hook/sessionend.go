package hook

import (
	"github.com/sviatsviatsviat/wat/internal/hook/internal/claude"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/copilot"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/cursor"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// SessionEndEvent is the normalized view of a SessionEnd hook invocation.
type SessionEndEvent = model.SessionEndEvent

// SessionEndHandler handles observe-only SessionEnd events.
type SessionEndHandler = model.SessionEndHandler

// OnSessionEnd registers an observe-only handler for SessionEnd events.
func (c *hooks) OnSessionEnd(fn SessionEndHandler) *hooks {
	if fn == nil {
		return c
	}
	return c.appendParts(
		claude.RegisterSessionEnd(fn),
		copilot.RegisterSessionEnd(fn),
		cursor.RegisterSessionEnd(fn),
	)
}
