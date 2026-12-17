package claude

import (
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Register adds Claude Code to r, the Registry that the composition root takes
// every agent from.
func Register(r *composition.Registry) {
	var events hooks.Events
	events.Add(PreToolUseTarget(), hooks.NewDecoder(Dialect, (*PreToolUseEvent).BindToolInput), preToolUseResponder())
	events.Add(StopTarget(), hooks.NewDecoder[StopEvent](Dialect, nil), stopResponder())
	events.Add(SubagentStopTarget(), hooks.NewDecoder[SubagentStopEvent](Dialect, nil), stopResponder())
	// A runner failure exits 2, which makes Claude deny: exit 2 blocks and gives
	// the model stderr, not stdout, while exit 1 proceeds. See
	// https://code.claude.com/docs/en/hooks.md.
	const failClosedExit = 2
	r.Register(Dialect, hookConfig(), failClosedExit, disabledHooks, events.Decoders, events.Responders)
}

func hookConfig() hooks.HookConfig {
	return hooks.HookConfig{Path: ".claude/settings.json", Commands: installedCommands, Reconcile: reconcile}
}

func preToolUseResponder() hooks.Responder {
	// Reasons are joined, as no verdict ends the run: the remaining hooks still
	// run.
	return hooks.NewResponder(mergeAsks, nil, encodeAsk)
}

func stopResponder() hooks.Responder {
	// Reasons are joined, as a block keeps the agent working: the remaining
	// hooks still run. It serves Stop and SubagentStop.
	return hooks.NewResponder(mergeFollowUps, nil, encodeFollowUp)
}
