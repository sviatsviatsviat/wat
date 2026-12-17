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
)

// Register adds Cursor to r, the Registry that the composition root takes every
// agent from.
func Register(r *common.Registry) {
	// Cursor runs project hooks from the project root:
	// https://cursor.com/docs/hooks
	config := common.FlatHookConfig{File: ".cursor/hooks.json"}.HookConfig()
	var events common.Events
	events.Add(pretooluse.Target(), common.NewDecoder(event.Dialect, (*pretooluse.Event).BindToolInput), event.PermissionResponder())
	events.Add(beforeshellexecution.Target(), common.NewDecoder[beforeshellexecution.Event](event.Dialect, nil), event.PermissionResponder())
	events.Add(beforemcpexecution.Target(), common.NewDecoder(event.Dialect, (*beforemcpexecution.Event).BindToolInput), event.PermissionResponder())
	events.Add(beforereadfile.Target(), common.NewDecoder[beforereadfile.Event](event.Dialect, nil), event.PermissionResponder())
	events.Add(stopevent.Target(), common.NewDecoder[stopevent.Event](event.Dialect, nil), stopevent.Responder())
	events.Add(subagentstop.Target(), common.NewDecoder[subagentstop.Event](event.Dialect, nil), stopevent.Responder())
	r.Register(event.Dialect, config, event.FailClosedExit, nil, events.Decoders, events.Responders)
}
