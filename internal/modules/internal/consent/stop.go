package consent

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

// StopRun returns the Run of a guard's Stop and SubagentStop hooks, which
// share one (subagentstop.Run is stop.Run).
//
// The hook has no opinion when the agent is already continuing because a stop
// hook asked it to (Claude and Copilot's StopHookActive, or Cursor's loop
// count of the turn or of the subagent), so it cannot loop. Otherwise scan
// returns the guard's Scan, or nil when the guard's settings give it nothing to
// look for, in which case git never runs. newRepo
// returns the Repo of the working tree at the root of env. The follow-up is
// the Scan's FollowUp; its error is the hook's.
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

// continuing reports whether the agent resumed because a stop hook asked it
// to.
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
