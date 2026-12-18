package git

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Register adds git to r. wat does not install git hooks, so it has only a
// runner.
func Register(r *composition.Registry) {
	var events hooks.Events
	events.Add(CommitMsg.Target(), decodeCommitMsg, common.ReasonResponder[CommitMsgEvent](encodeRejection))
	r.RegisterRunner(dialect, rejectExit, events.Decoders, events.Responders)
}

func decodeCommitMsg(raw []byte) (any, error) {
	return CommitMsgEvent{Message: string(raw)}, nil
}

func encodeRejection(o *CommitMsgOutput) ([]byte, int, error) {
	return fmt.Appendln(nil, o.Reason()), rejectExit, nil
}

const (
	dialect    = "git"
	rejectExit = 1
)
