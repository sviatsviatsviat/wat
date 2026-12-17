package copilot

import "github.com/sviatsviatsviat/wat/internal/agents/common"

// AgentStop is the Stop event, whose hooks block completion and feed a reason
// back to the agent. Skip a block when AgentStopEvent.StopHookActive is true;
// Copilot also caps consecutive blocks.
var AgentStop = common.NewReasonEvent[AgentStopEvent](Dialect, "Stop")

func encodeAgentStop[E any](o *common.ReasonOutput[E]) ([]byte, int, error) {
	if o.Reason() == "" {
		return nil, 0, nil
	}
	// The Copilot Hooks reference uses these names for both camelCase and VS
	// Code compatible configs, and for both Stop and SubagentStop.
	return common.EncodeJSON(map[string]any{"decision": "block", "reason": o.Reason()}, 0)
}
