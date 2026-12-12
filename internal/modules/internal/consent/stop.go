package consent

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

// StopRun returns a guard's Stop and SubagentStop Run. It stays quiet after a
// stop hook forced continuation, to avoid loops. A nil Scan skips git.
func StopRun(newRepo func(root string) Repo, scan func() (*Scan, error)) stop.Run {
	// Shell writes and generated files never show in a command line, so only
	// this scan of the branch catches them.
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

// GuardHooks returns a guard's hooks: pre on PreTool, and run on Stop and
// SubagentStop, so that it reports before the agent or a subagent finishes.
func GuardHooks(pre pretool.Run, run stop.Run) []common.Hook {
	return []common.Hook{pretool.Hook{Run: pre}, stop.Hook{Run: run}, subagentstop.Hook{Run: run}}
}
