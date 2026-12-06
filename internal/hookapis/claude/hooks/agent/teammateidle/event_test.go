package teammateidle

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestDecode_TeammateIdle(t *testing.T) {
	hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"TeammateIdle"}`)

	out := hooktest.Encode(t, claude.ContextExitBlock(Target(), "").WithContinue(false).WithStopReason("done"), event.SuccessExit)
	got := hooktest.Object(t, out)
	if got["continue"] != false || got["stopReason"] != "done" {
		t.Fatalf("got %s", out)
	}
}

func TestEncode_TeammateIdleBlock(t *testing.T) {
	out := hooktest.Encode(t, claude.BlockExit(Target(), "keep working"), event.BlockExit)
	if string(out) != "keep working" {
		t.Fatalf("body = %q", out)
	}
}
