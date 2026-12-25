package git

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Register adds git to r. wat does not install git hooks, so it has only a
// runner.
func Register(r *composition.Registry) {
	var events hooks.Events
	events.Add(CommitMsg, decodeCommitMsg, hooks.NewResponder(joinRejections, encodeRejection))
	r.RegisterRunner(dialect, events.Decoders, events.Responders)
}

func decodeCommitMsg(raw []byte) (any, error) {
	return CommitMsgEvent{Message: string(raw)}, nil
}

func joinRejections(acc, out *CommitMsgOutput) *CommitMsgOutput {
	return &CommitMsgOutput{Reason: fmt.Sprintf("%s\n\n%s", acc.Reason, out.Reason)}
}

func encodeRejection(o *CommitMsgOutput) ([]byte, int, error) {
	const rejectExit = 1
	return fmt.Appendln(nil, o.Reason), rejectExit, nil
}

const dialect = "git"
