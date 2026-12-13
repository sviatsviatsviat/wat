package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

// Adapter contains the native hook constructors of an agent. Each constructor
// accepts the handler for the corresponding portable event. A nil constructor
// leaves that event unsupported.
type Adapter struct {
	PreTool      func(pretool.Run) common.Hook
	SubagentStop func(subagentstop.Run) common.Hook
	Stop         func(stop.Run) common.Hook
}

// Adapt builds the native hook that runs h and returns false for hooks the agent cannot adapt.
func (m Adapter) Adapt(h common.Hook) (common.Hook, bool) {
	switch h := h.(type) {
	case pretool.Hook:
		return adapt(m.PreTool, h.Run)
	case subagentstop.Hook:
		return adapt(m.SubagentStop, h.Run)
	case stop.Hook:
		return adapt(m.Stop, h.Run)
	}
	return nil, false
}

func adapt[R any](build func(R) common.Hook, run R) (common.Hook, bool) {
	if build == nil {
		return nil, false
	}
	return build(run), true
}
