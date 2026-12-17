package agentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Responder joins the reasons of every hook's Output, as a follow-up keeps the
// agent working: the remaining hooks still run. It serves AgentStop and
// SubagentStop.
func Responder() hooks.Responder {
	return hooks.NewResponder(mergeAgentStops, nil, encodeAgentStop)
}

func mergeAgentStops(acc, out *Output) *Output {
	return &Output{reason: common.JoinReasons(acc.reason, out.reason)}
}

func encodeAgentStop(o *Output) ([]byte, int, error) {
	if o.reason == "" {
		return nil, 0, nil
	}
	// The Copilot Hooks reference uses these names for both camelCase and VS
	// Code compatible configs, and for both Stop and SubagentStop.
	return common.EncodeJSON(map[string]any{"decision": "block", "reason": o.reason}, 0)
}
