package worktreecreate

import "github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"

// Path returns a worktree-path result for command-hook stdout.
func Path(path string) Output {
	return worktreeResult{worktreePath: path}.WithCommon(event.Common{})
}
