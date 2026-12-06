package consent

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// StopRun returns the Run of a guard's Stop and SubagentStop hooks, which
// share one (subagentstop.Run is stop.Run).
//
// The hook has no opinion when the agent is already continuing because a stop
// hook asked it to (Claude and Copilot's StopHookActive, or Cursor's loop
// count of the turn or of the subagent), so it cannot loop. Otherwise scan
// returns the guard's Scan for the environment, or nil when the guard's
// settings give it nothing to look for, in which case git never runs. newRepo
// returns the Repo of the working tree at the root of env. The follow-up is
// the Scan's FollowUp; its error is the hook's.
func StopRun(newRepo func(root string) Repo, scan func(env common.Env) (*Scan, error)) stop.Run {
	return func(ctx context.Context, env common.Env, e stop.Event) (*stop.Result, error) {
		if continuing(e) {
			return nil, nil
		}
		s, err := scan(env)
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
