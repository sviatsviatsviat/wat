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
	common.AddEvent[pretooluse.Event, *event.PermissionOutput](&events, runtime.Codec, pretooluse.Target(), (*pretooluse.Event).BindToolInput)
	common.AddEvent[beforeshellexecution.Event, *event.PermissionOutput](&events, runtime.Codec, beforeshellexecution.Target(), nil)
	common.AddEvent[beforemcpexecution.Event, *event.PermissionOutput](&events, runtime.Codec, beforemcpexecution.Target(), (*beforemcpexecution.Event).BindToolInput)
	common.AddEvent[beforereadfile.Event, *event.PermissionOutput](&events, runtime.Codec, beforereadfile.Target(), nil)
	common.AddEvent[stopevent.Event, *stopevent.Output](&events, runtime.Codec, stopevent.Target(), nil)
	common.AddEvent[subagentstop.Event, *subagentstop.Output](&events, runtime.Codec, subagentstop.Target(), nil)
	r.Register(runtime.Dialect, config, event.FailClosedExit, nil, events.Decoders, events.Responders)
}
