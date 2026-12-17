package adapters

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

// Portable turns portable hooks into one agent's native hooks. Each field builds
// them for one portable event; a nil field leaves that event unsupported.
type Portable struct {
	PreTool      func(common.Hook) []common.Hook
	SubagentStop func(common.Hook) []common.Hook
	Stop         func(common.Hook) []common.Hook
}

// To returns the adapter from the portable model to agent.
func (m Portable) To(agent string) common.Adapter {
	return common.Adapter{From: model.Dialect, To: agent, Adapt: m.adapt}
}

func (m Portable) adapt(h common.Hook) []common.Hook {
	var build func(common.Hook) []common.Hook
	switch h.Target.Event {
	case pretool.Event{}.Target().Event:
		build = m.PreTool
	case subagentstop.Event{}.Target().Event:
		build = m.SubagentStop
	case stop.Event{}.Target().Event:
		build = m.Stop
	}
	if build == nil {
		return nil
	}
	return build(h)
}
