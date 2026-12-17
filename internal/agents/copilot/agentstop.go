package copilot

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
)

// AgentStopOutput is the response for AgentStop and SubagentStop events.
// Construct via AgentStopFollowUp or SubagentStopFollowUp. A nil value is a no-op.
type AgentStopOutput struct {
	reason string
}

// AgentStopFollowUp blocks completion and feeds reason back to the agent. Skip
// it when AgentStopEvent.StopHookActive is true; Copilot also caps consecutive
// blocks.
func AgentStopFollowUp(reason string) *AgentStopOutput {
	return &AgentStopOutput{reason: reason}
}

func mergeAgentStops(acc, out *AgentStopOutput) *AgentStopOutput {
	return &AgentStopOutput{reason: common.JoinReasons(acc.reason, out.reason)}
}

func encodeAgentStop(o *AgentStopOutput) ([]byte, int, error) {
	if o.reason == "" {
		return nil, 0, nil
	}
	// The Copilot Hooks reference uses these names for both camelCase and VS
	// Code compatible configs, and for both Stop and SubagentStop.
	return common.EncodeJSON(map[string]any{"decision": "block", "reason": o.reason}, 0)
}
