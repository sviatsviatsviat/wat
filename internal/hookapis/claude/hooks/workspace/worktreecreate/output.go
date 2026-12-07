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

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Common.IsZero() && o.Fields.worktreePath == ""
}
