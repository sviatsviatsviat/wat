package common

import (
	"github.com/sviatsviatsviat/wat/internal/agents/portable/model"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/core/adapters"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Portable turns portable hooks into one agent's native hooks. Each field builds
// them for one portable event; a nil field leaves that event unsupported.
type Portable struct {
	PreTool      func(hooks.Hook) []hooks.Hook
	SubagentStop func(hooks.Hook) []hooks.Hook
	Stop         func(hooks.Hook) []hooks.Hook
}

// To returns the adapter from the portable model to agent.
func (m Portable) To(agent string) adapters.Adapter {
	return adapters.Adapter{From: model.Dialect, To: agent, Adapt: m.adapt}
}

func (m Portable) adapt(h hooks.Hook) []hooks.Hook {
	var build func(hooks.Hook) []hooks.Hook
	switch h.Target.Event {
	case pretool.Target().Event:
		build = m.PreTool
	case subagentstop.Target().Event:
		build = m.SubagentStop
	case stop.Target().Event:
		build = m.Stop
	}
	if build == nil {
		return nil
	}
	return build(h)
}
