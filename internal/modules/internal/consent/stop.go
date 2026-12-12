package consent

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

// StopRun returns a guard's Stop and SubagentStop Run. It stays quiet after a
// stop hook forced continuation, to avoid loops. A nil Scan skips git.
func StopRun(newRepo func(root string) Repo, scan func() (*Scan, error)) stop.Run {
	return func(ctx context.Context, env common.Env, e stop.Event) (*stop.Result, error) {
		if continuing(e) {
			return nil, nil
		}
		s, err := scan()
		if err != nil || s == nil {
			return nil, err
		}
		text, err := s.FollowUp(ctx, newRepo(env.Root()))
		if err != nil || text == "" {
			return nil, err
		}
		return stop.FollowUp(text), nil
	}
}

func continuing(e stop.Event) bool {
	if e.Turn != nil && (e.Turn.StopHookActive || e.Turn.LoopCount > 0) {
		return true
	}
	return e.Subagent != nil && e.Subagent.LoopCount > 0
}

// StopHooks returns the Stop and the SubagentStop hook of a guard, which both
// run run, so that the guard reports its scan before the main agent or a
// subagent finishes.
func StopHooks(run stop.Run) (stop.Hook, subagentstop.Hook) {
	return stop.Hook{Run: run}, subagentstop.Hook{Run: run}
}
