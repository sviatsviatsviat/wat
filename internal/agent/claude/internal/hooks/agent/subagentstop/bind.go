package subagentstop

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// RegisterHandler registers this event handler on d.
func RegisterHandler(d *hookkit.Dialect, fn func(context.Context, Event, stopevent.Results) (stopevent.Output, error)) {
	if fn == nil {
		return
	}
	register(d.Codec())
	hookkit.RegisterWith(d, stopevent.NewResults(event.SubagentStop), fn)
}
