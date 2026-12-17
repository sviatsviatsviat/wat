package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforemcpexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforereadfile"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforeshellexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/runtime"
)

// Register adds Cursor to r, the Registry that the composition root takes every
// agent from.
func Register(r *common.Registry) {
	// Cursor runs project hooks from the project root:
	// https://cursor.com/docs/hooks
	config := common.FlatHookConfig{File: ".cursor/hooks.json"}.HookConfig()
	var events common.Events
	common.AddEvent[pretooluse.Event](&events, runtime.Dialect, pretooluse.Target(), (*pretooluse.Event).BindToolInput, event.PermissionResponder())
	common.AddEvent[beforeshellexecution.Event](&events, runtime.Dialect, beforeshellexecution.Target(), nil, event.PermissionResponder())
	common.AddEvent[beforemcpexecution.Event](&events, runtime.Dialect, beforemcpexecution.Target(), (*beforemcpexecution.Event).BindToolInput, event.PermissionResponder())
	common.AddEvent[beforereadfile.Event](&events, runtime.Dialect, beforereadfile.Target(), nil, event.PermissionResponder())
	common.AddEvent[stopevent.Event](&events, runtime.Dialect, stopevent.Target(), nil, stopevent.Responder())
	common.AddEvent[subagentstop.Event](&events, runtime.Dialect, subagentstop.Target(), nil, stopevent.Responder())
	r.Register(runtime.Dialect, config, event.FailClosedExit, nil, events.Decoders, events.Responders)
}
