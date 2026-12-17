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
	events.Add(pretooluse.Target(), common.NewDecoder(runtime.Dialect, (*pretooluse.Event).BindToolInput), pretooluse.Responder())
	events.Add(stopevent.Target(), common.NewDecoder[stopevent.Event](runtime.Dialect, nil), stopevent.Responder())
	events.Add(subagentstop.Target(), common.NewDecoder[subagentstop.Event](runtime.Dialect, nil), stopevent.Responder())
	r.Register(runtime.Dialect, hookConfig(), event.FailClosedExit, disabledHooks, events.Decoders, events.Responders)
}
