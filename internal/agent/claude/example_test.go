package claude_test

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/agent/claude"
	"github.com/sviatsviatsviat/wat/internal/run"
)

func ExampleUseHooks() {
	hooks := claude.UseHooks().PreToolUse(func(ctx context.Context, hook claude.PreToolUse, r claude.PreToolUseResults) (claude.PreToolUseOutput, error) {
		if _, ok := hook.ToolInput.AsBash(); ok {
			return r.Deny("blocked"), nil
		}
		return r.Noop(), nil
	})
	// Module registration: module.Module{Hooks: []run.Hooks{hooks}}
	_ = hooks
	_ = run.Dispatch
}
