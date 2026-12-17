package copilot

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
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
	events.Add(PreToolUseTarget(), hooks.NewDecoder(Dialect, (*PreToolUseEvent).BindToolInput), preToolUseResponder())
	events.Add(AgentStopTarget(), hooks.NewDecoder[AgentStopEvent](Dialect, nil), agentStopResponder())
	events.Add(SubagentStopTarget(), hooks.NewDecoder[SubagentStopEvent](Dialect, nil), agentStopResponder())
	// A runner failure exits 1, which makes Copilot deny: it blocks on non-zero
	// exits but 2, a warning. See
	// https://docs.github.com/en/copilot/reference/hooks-reference.
	const failClosedExit = 1
	r.Register(Dialect, config, failClosedExit, nil, events.Decoders, events.Responders)
}

func agentStopResponder() hooks.Responder {
	// Reasons are joined, as a follow-up keeps the agent working: the remaining
	// hooks still run. It serves AgentStop and SubagentStop.
	return hooks.NewResponder(mergeAgentStops, nil, encodeAgentStop)
}

func preToolUseResponder() hooks.Responder {
	// Reasons are joined, as no verdict ends the run: the remaining hooks still
	// run.
	return hooks.NewResponder(mergeToolPermissions, nil, encodeToolPermission)
}
