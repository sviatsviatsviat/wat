package copilot

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot/event"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Register adds GitHub Copilot to r, the Registry that the composition root takes
// every agent from.
func Register(r *composition.Registry) {
	// Copilot resolves cwd against the repository root, and does not document
	// where a command without one runs:
	// https://docs.github.com/en/copilot/reference/hooks-configuration
	config := common.FlatHookConfig{File: ".github/hooks/wat.json", Cwd: "."}.HookConfig()
	var events hooks.Events
	events.Add(pretooluse.Target(), hooks.NewDecoder(event.Dialect, (*pretooluse.Event).BindToolInput), pretooluse.Responder())
	events.Add(agentstop.Target(), hooks.NewDecoder[agentstop.Event](event.Dialect, nil), agentstop.Responder())
	events.Add(subagentstop.Target(), hooks.NewDecoder[subagentstop.Event](event.Dialect, nil), agentstop.Responder())
	r.Register(event.Dialect, config, event.FailClosedExit, nil, events.Decoders, events.Responders)
}
