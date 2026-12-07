package worktreecreate

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type worktreeResult struct {
	worktreePath string
}

// EncodeCommon renders this output as a plain worktree path on stdout for Claude Code
// command hooks. An empty path is a no-op encode (nil body, exit 0); the host
// treats a missing path as worktree-creation failure.
func (f worktreeResult) EncodeCommon(_ event.Common) ([]byte, int, error) {
	if f.worktreePath == "" {
		return nil, event.SuccessExit, nil
	}
	return []byte(f.worktreePath), event.SuccessExit, nil
}

// WithCommon rebuilds the response with replacement common fields.
func (f worktreeResult) WithCommon(common event.Common) Output {
	return event.NewResponse[output](common, f)
}

// MergeFields folds the response fields for this event.
func (f worktreeResult) MergeFields(b worktreeResult, mergedCommon event.Common, warnings []string) (common.Output, []string, error) {
	worktreePath, w := common.TakeLastString("worktreePath", f.worktreePath, b.worktreePath)
	if w != "" {
		warnings = append(warnings, w)
	}
	merged := worktreeResult{
		worktreePath: worktreePath,
	}
	return merged.WithCommon(mergedCommon), warnings, nil
}
