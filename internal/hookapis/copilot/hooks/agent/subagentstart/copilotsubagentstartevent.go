package subagentstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

type copilotSubagentStartEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotSubagentStartEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
