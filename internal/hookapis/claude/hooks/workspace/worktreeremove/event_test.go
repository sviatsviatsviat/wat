package worktreeremove

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_WorktreeRemove(t *testing.T) {
	hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"WorktreeRemove","worktree_path":"/wt"}`)
}
