package guard

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

const postToolState = moduleName + "-posttool"

func postToolRun(s *hookSettings, newRepo func(root string) consent.Repo) portable.PostToolRun {
	return func(ctx context.Context, env hooks.Env, e portable.PostToolEvent) (*portable.PostToolResult, error) {
		// A shell command can change a file in ways its command line does not
		// show, so only Bash is scanned: no PreTool hook can judge it.
		if e.Tool == nil || e.Tool.Name != portable.ToolBash {
			return nil, nil
		}
		// PostTool only informs, so it keeps its own record and Stop still blocks.
		text, err := report(ctx, newRepo(env.Root), s, postToolState)
		if err != nil || text == "" {
			return nil, err
		}
		return portable.Inform(text), nil
	}
}
