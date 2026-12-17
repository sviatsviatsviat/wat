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
	common.AddEvent[pretooluse.Event, *pretooluse.Output](&events, runtime.Codec, pretooluse.Target(), (*pretooluse.Event).BindToolInput)
	common.AddEvent[stopevent.Event, *stopevent.Output](&events, runtime.Codec, stopevent.Target(), nil)
	common.AddEvent[subagentstop.Event, *subagentstop.Output](&events, runtime.Codec, subagentstop.Target(), nil)
	r.Register(runtime.Dialect, hookConfig(), event.FailClosedExit, disabledHooks, events.Decoders, events.Responders)
}
