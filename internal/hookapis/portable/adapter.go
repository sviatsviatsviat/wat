package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

// Adapter turns portable hooks into one agent's native hooks. Each field builds
// them for one portable event; a nil field leaves that event unsupported.
type Adapter struct {
	PreTool      func(common.Hook) []common.Hook
	SubagentStop func(common.Hook) []common.Hook
	Stop         func(common.Hook) []common.Hook
}

// Adapt returns the native hooks that run h, none when h is not portable or the
// agent does not support its event.
func (m Adapter) Adapt(h common.Hook) []common.Hook {
	if h.Target.Agent != model.Dialect {
		return nil
	}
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
