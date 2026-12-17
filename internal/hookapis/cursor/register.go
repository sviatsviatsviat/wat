package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforemcpexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforereadfile"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforeshellexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/pretooluse"
)

// Register adds Cursor to r, the Registry that the composition root takes every
// agent from.
func Register(r *common.Registry) {
	// Cursor runs project hooks from the project root:
	// https://cursor.com/docs/hooks
	config := common.FlatHookConfig{File: ".cursor/hooks.json"}.HookConfig()
	var events hooks.Events
	events.Add(pretooluse.Target(), hooks.NewDecoder(event.Dialect, (*pretooluse.Event).BindToolInput), event.PermissionResponder())
	events.Add(beforeshellexecution.Target(), hooks.NewDecoder[beforeshellexecution.Event](event.Dialect, nil), event.PermissionResponder())
	events.Add(beforemcpexecution.Target(), hooks.NewDecoder(event.Dialect, (*beforemcpexecution.Event).BindToolInput), event.PermissionResponder())
	events.Add(beforereadfile.Target(), hooks.NewDecoder[beforereadfile.Event](event.Dialect, nil), event.PermissionResponder())
	events.Add(stopevent.Target(), hooks.NewDecoder[stopevent.Event](event.Dialect, nil), stopevent.Responder())
	events.Add(subagentstop.Target(), hooks.NewDecoder[subagentstop.Event](event.Dialect, nil), stopevent.Responder())
	r.Register(event.Dialect, config, event.FailClosedExit, nil, events.Decoders, events.Responders)
}
