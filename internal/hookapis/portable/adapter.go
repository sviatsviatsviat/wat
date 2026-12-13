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

// Adopt builds the native hook that runs h and returns false for hooks the agent cannot adopt.
func (m Adapter) Adopt(h common.Hook) (common.Hook, bool) {
	switch h := h.(type) {
	case pretool.Hook:
		return adopt(m.PreTool, h.Run)
	case subagentstop.Hook:
		return adopt(m.SubagentStop, h.Run)
	case stop.Hook:
		return adopt(m.Stop, h.Run)
	}
	return nil, false
}

func adopt[R any](build func(R) common.Hook, run R) (common.Hook, bool) {
	if build == nil {
		return nil, false
	}
	return build(run), true
}
