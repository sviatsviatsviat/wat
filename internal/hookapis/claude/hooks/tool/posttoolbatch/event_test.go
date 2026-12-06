package posttoolbatch

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestDecode_PostToolBatch(t *testing.T) {
	hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"PostToolBatch"}`)
}

func TestEncode_PostToolBatchContext(t *testing.T) {
	out := hooktest.Encode(t, claude.ContextDecision(Target(), "batch note"), event.SuccessExit)
	got := hooktest.Object(t, out)
	hso, ok := got["hookSpecificOutput"].(map[string]any)
	if !ok || hso["additionalContext"] != "batch note" {
		t.Fatalf("got %s", out)
	}
}

func TestEncode_PostToolBatchBlock(t *testing.T) {
	out := hooktest.Encode(t, claude.BlockDecision(Target(), "stop loop"), event.SuccessExit)
	if !strings.Contains(string(out), `"decision":"block"`) || !strings.Contains(string(out), "stop loop") {
		t.Fatalf("got %s", out)
	}
}
