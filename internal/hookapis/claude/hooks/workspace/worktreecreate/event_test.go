package worktreecreate

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestDecode_WorktreeCreate(t *testing.T) {
	ev := hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"WorktreeCreate","name":"feature-auth"}`)
	if ev.Name != "feature-auth" {
		t.Fatalf("Name = %q", ev.Name)
	}
}

func TestEncode_Path_plainStdout(t *testing.T) {
	out := hooktest.Encode(t, Path("/tmp/wt"), event.SuccessExit)
	if string(out) != "/tmp/wt" {
		t.Fatalf("stdout = %q, want plain path", out)
	}
	if json.Valid(out) {
		t.Fatalf("command-hook path must not be JSON, got %s", out)
	}
}

func TestEncode_Path_ignoresCommonJSON(t *testing.T) {
	out := hooktest.Encode(t, Path("/tmp/wt").WithSystemMessage("note").WithContinue(true), event.SuccessExit)
	if string(out) != "/tmp/wt" {
		t.Fatalf("stdout = %q, want plain path only", out)
	}
	if bytes.Contains(out, []byte("systemMessage")) || bytes.Contains(out, []byte("hookSpecificOutput")) {
		t.Fatalf("Common/JSON fields must not appear on command-hook stdout: %s", out)
	}
}

func TestEncode_emptyPath(t *testing.T) {
	out := hooktest.Encode(t, (output{}), event.SuccessExit)
	if out != nil {
		t.Fatalf("empty path encode = %q, want nil", out)
	}
	if !(output{}).IsZero() {
		t.Fatal("empty worktree create output should be zero")
	}
}

func TestMerge_Path_lastWins(t *testing.T) {
	a := Path("/tmp/a")
	b := Path("/tmp/b")
	merged := hooktest.Merge(t, a, b, common.OverwriteWarning("worktreePath"))
	out := hooktest.Encode(t, merged.(Output), event.SuccessExit)
	if string(out) != "/tmp/b" {
		t.Fatalf("merged path = %q, want /tmp/b", out)
	}
}
