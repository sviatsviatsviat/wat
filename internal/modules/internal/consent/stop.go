package consent

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// StopRun returns a guard's Stop and SubagentStop Run. It stays quiet after a
// stop hook forced continuation, to avoid loops. A nil Scan skips git.
func StopRun(newRepo func(root string) Repo, scan func() (*Scan, error)) portable.StopRun {
	// Shell writes and generated files never show in a command line, so only
	// this scan of the branch catches them.
	return func(ctx context.Context, env hooks.Env, e portable.StopEvent) (*portable.StopResult, error) {
		if Continuing(e) {
			return nil, nil
		}
		s, err := scan()
		if err != nil || s == nil {
			return nil, err
		}
		text, err := s.FollowUp(ctx, newRepo(env.Root))
		if err != nil || text == "" {
			return nil, err
		}
		return portable.FollowUp(text), nil
	}
}

// Continuing reports whether e follows a stop hook that forced the agent to
// continue, when a guard stays quiet to avoid loops.
func Continuing(e portable.StopEvent) bool {
	if e.Turn != nil && (e.Turn.StopHookActive || e.Turn.LoopCount > 0) {
		return true
	}
	return e.Subagent != nil && e.Subagent.LoopCount > 0
}

// GuardHooks returns a guard's hooks: pre on PreTool, and run on Stop and
// SubagentStop, so that it reports before the agent or a subagent finishes.
func GuardHooks(pre portable.PreToolRun, run portable.StopRun) []hooks.Hook {
	return []hooks.Hook{portable.NewPreToolHook(pre), portable.NewStopHook(run), portable.NewSubagentStopHook(run)}
}
