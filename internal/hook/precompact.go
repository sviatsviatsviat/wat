package hook

import (
	"github.com/sviatsviatsviat/wat/internal/hook/internal/claude"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/copilot"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/cursor"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// PreCompactEvent is the normalized view of a PreCompact hook invocation.
// Portable CompactInfo exposes only fields all three agents share (trigger and,
// when present, custom instructions). Cursor-only compaction metrics and
// user_message output require internal/agent/cursor.PreCompact.
type PreCompactEvent = model.PreCompactEvent

// PreCompactHandler handles observe-only PreCompact events.
type PreCompactHandler = model.PreCompactHandler

// OnPreCompact registers an observe-only handler for PreCompact events.
// Unlike internal/agent/cursor.PreCompact, this portable registration cannot emit a
// user_message; use the native Cursor registrar for that capability.
func (c *hooks) OnPreCompact(fn PreCompactHandler) *hooks {
	if fn == nil {
		return c
	}
	return c.appendParts(
		claude.RegisterPreCompact(fn),
		copilot.RegisterPreCompact(fn),
		cursor.RegisterPreCompact(fn),
	)
}
