package copilot_test

import (
	"context"

	"github.com/sviatsviatsviat/wat/sdk/copilot"
	"github.com/sviatsviatsviat/wat/sdk/run"
)

func ExampleUseHooks() {
	hooks := copilot.UseHooks().PreToolUse(func(ctx context.Context, hook copilot.PreToolUse, r copilot.PreToolResults) (copilot.PreToolOutput, error) {
		if hook.ToolName == "powershell" {
			return r.Deny("blocked"), nil
		}
		return r.Noop(), nil
	})
	// Module registration: module.Module{Hooks: []run.Hooks{hooks}}
	_ = hooks
	_ = run.Dispatch
}
