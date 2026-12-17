package copilot

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/runtime"
)

// Register adds GitHub Copilot to r, the Registry that the composition root takes
// every agent from.
func Register(r *common.Registry) {
	// Copilot resolves cwd against the repository root, and does not document
	// where a command without one runs:
	// https://docs.github.com/en/copilot/reference/hooks-configuration
	config := common.FlatHookConfig{File: ".github/hooks/wat.json", Cwd: "."}.HookConfig()
	var events common.Events
	common.AddEvent[pretooluse.Event, *pretooluse.Output](&events, runtime.Dialect, pretooluse.Target(), (*pretooluse.Event).BindToolInput)
	common.AddEvent[agentstop.Event, *agentstop.Output](&events, runtime.Dialect, agentstop.Target(), nil)
	common.AddEvent[subagentstop.Event, *subagentstop.Output](&events, runtime.Dialect, subagentstop.Target(), nil)
	r.Register(runtime.Dialect, config, event.FailClosedExit, nil, events.Decoders, events.Responders)
}
