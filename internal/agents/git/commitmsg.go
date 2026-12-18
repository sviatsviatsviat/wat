package git

import "github.com/sviatsviatsviat/wat/internal/agents/common"

// CommitMsgEvent is the commit-msg event, which git reports before it makes a
// commit, a merge commit included.
type CommitMsgEvent struct {
	// Message is the content of the file git names in the hook's argument, with
	// the comment lines that git removes afterwards.
	Message string
}

// CommitMsgOutput rejects the commit and tells the user why.
type CommitMsgOutput = common.ReasonOutput[CommitMsgEvent]

// CommitMsg is the commit-msg event. An output of its hooks aborts the commit,
// as git does when the hook exits with a non-zero status:
// https://git-scm.com/docs/githooks#_commit_msg
var CommitMsg = common.NewReasonEvent[CommitMsgEvent](dialect, "commit-msg")
