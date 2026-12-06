package worktreecreate

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"

// Path returns a worktree-path result for command-hook stdout.
func Path(path string) Output {
	return worktreeResult{worktreePath: path}.WithCommon(event.Common{})
}
