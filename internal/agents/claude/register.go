package claude

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Register adds Claude Code to r, the Registry that the composition root takes
// every agent from.
func Register(r *composition.Registry) {
	var events hooks.Events
	events.Add(PreToolUse.Target(), hooks.NewDecoder(Dialect, (*PreToolUseEvent).BindToolInput), common.ReasonResponder(encodeAsk))
	events.Add(PostToolUse.Target(), hooks.NewDecoder(Dialect, (*PostToolUseEvent).BindToolInput), common.ReasonResponder(encodeAdditionalContext))
	events.Add(Stop.Target(), hooks.NewDecoder[StopEvent](Dialect, nil), common.ReasonResponder(encodeFollowUp(Stop)))
	events.Add(SubagentStop.Target(), hooks.NewDecoder[SubagentStopEvent](Dialect, nil), common.ReasonResponder(encodeFollowUp(SubagentStop)))
	// A runner failure exits 2, which makes Claude deny: exit 2 blocks and gives
	// the model stderr, not stdout, while exit 1 proceeds. See
	// https://code.claude.com/docs/en/hooks.md.
	const failClosedExit = 2
	r.Register(Dialect, hookConfig(), failClosedExit, disabledHooks, events.Decoders, events.Responders)
}

func hookConfig() hooks.HookConfig {
	return hooks.HookConfig{Path: ".claude/settings.json", Commands: installedCommands, Reconcile: reconcile}
}

func encodeFollowUp[E any](event common.ReasonEvent[E]) func(*common.ReasonOutput[E]) ([]byte, int, error) {
	return func(o *common.ReasonOutput[E]) ([]byte, int, error) {
		return marshalHookOutput(event.Target().Event, func(top, _ map[string]any) {
			top["decision"] = "block"
			if o.Reason() != "" {
				top["reason"] = o.Reason()
			}
		})
	}
}
