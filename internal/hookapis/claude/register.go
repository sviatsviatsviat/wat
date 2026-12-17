package claude

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Register adds Claude Code to r, the Registry that the composition root takes
// every agent from.
func Register(r *common.Registry) {
	var events hooks.Events
	events.Add(pretooluse.Target(), hooks.NewDecoder(event.Dialect, (*pretooluse.Event).BindToolInput), pretooluse.Responder())
	events.Add(stopevent.Target(), hooks.NewDecoder[stopevent.Event](event.Dialect, nil), stopevent.Responder())
	events.Add(subagentstop.Target(), hooks.NewDecoder[subagentstop.Event](event.Dialect, nil), stopevent.Responder())
	r.Register(event.Dialect, hookConfig(), event.FailClosedExit, disabledHooks, events.Decoders, events.Responders)
}
