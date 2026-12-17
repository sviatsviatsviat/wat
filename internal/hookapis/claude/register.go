package claude

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Register adds Claude Code to r, the Registry that the composition root takes
// every agent from.
func Register(r *common.Registry) {
	var events common.Events
	common.AddEvent[pretooluse.Event](&events, runtime.Dialect, pretooluse.Target(), (*pretooluse.Event).BindToolInput, pretooluse.Responder())
	common.AddEvent[stopevent.Event](&events, runtime.Dialect, stopevent.Target(), nil, stopevent.Responder())
	common.AddEvent[subagentstop.Event](&events, runtime.Dialect, subagentstop.Target(), nil, stopevent.Responder())
	r.Register(runtime.Dialect, hookConfig(), event.FailClosedExit, disabledHooks, events.Decoders, events.Responders)
}
