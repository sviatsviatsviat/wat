package worktreecreate

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for this hook event.
// Construct via the builders in this package and With* methods.
// A nil value is a no-op.
//
// Encode writes a plain worktree path for Claude Code command hooks (the
// transport wat installs). HTTP hooks instead expect JSON
// hookSpecificOutput.worktreePath; wat does not emit that form.
// Shared Common With* fields remain for merge consistency but are not written
// to stdout for this event.
type Output interface {
	common.Output
	event.CommonSetters[worktreeResult, Output]
}

type output struct {
	event.CommonState[output, worktreeResult, Output]
}

type worktreeResult struct {
	worktreePath string
}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Common.IsZero() && o.Fields.worktreePath == ""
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
