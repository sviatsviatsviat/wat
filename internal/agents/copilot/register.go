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
	events.Add(PreToolUse.Target(), hooks.NewDecoder(Dialect, (*PreToolUseEvent).BindToolInput), common.ReasonResponder(encodeToolPermission))
	events.Add(PostToolUse.Target(), hooks.NewDecoder(Dialect, (*PostToolUseEvent).BindToolInput), common.ReasonResponder(encodeAdditionalContext))
	events.Add(AgentStop.Target(), hooks.NewDecoder[AgentStopEvent](Dialect, nil), common.ReasonResponder[AgentStopEvent](encodeAgentStop))
	events.Add(SubagentStop.Target(), hooks.NewDecoder[SubagentStopEvent](Dialect, nil), common.ReasonResponder[SubagentStopEvent](encodeAgentStop))
	// A runner failure exits 1, which makes Copilot deny: it blocks on non-zero
	// exits but 2, a warning. See
	// https://docs.github.com/en/copilot/reference/hooks-reference.
	const failClosedExit = 1
	r.Register(Dialect, config, failClosedExit, nil, events.Decoders, events.Responders)
}
