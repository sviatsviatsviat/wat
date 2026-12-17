package subagentstop

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// Run handles one Event of the portable SubagentStop event, the same as the Run
// of a Stop hook.
type Run = stop.Run

// NewHook returns the portable SubagentStop hook that runs run on the
// stop.Event of the subagent. A nil run fails when the hook is invoked.
func NewHook(run Run) common.Hook {
	var on func(context.Context, common.Env, Event) (*stop.Result, error)
	if run != nil {
		on = func(ctx context.Context, env common.Env, e Event) (*stop.Result, error) {
			return run(ctx, env, e.Event)
		}
	}
	return common.NewHook(Target(), on)
}
