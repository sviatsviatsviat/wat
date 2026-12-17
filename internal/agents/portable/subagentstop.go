package portable

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// SubagentStopEvent is the normalized view of a subagent finishing a turn.
type SubagentStopEvent struct {
	StopEvent
}

// SubagentStopTarget returns the portable target of SubagentStopEvent, which no
// agent sends.
func SubagentStopTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: "SubagentStop"}
}

// SubagentStopRun handles one StopEvent of a subagent, the same as the StopRun
// of a Stop hook.
type SubagentStopRun = StopRun

// NewSubagentStopHook returns the portable SubagentStop hook that runs run on
// the StopEvent of the subagent. A nil run fails when the hook is invoked.
func NewSubagentStopHook(run SubagentStopRun) hooks.Hook {
	var on func(context.Context, hooks.Env, SubagentStopEvent) (*StopResult, error)
	if run != nil {
		on = func(ctx context.Context, env hooks.Env, e SubagentStopEvent) (*StopResult, error) {
			return run(ctx, env, e.StopEvent)
		}
	}
	return hooks.NewHook(SubagentStopTarget(), on)
}
