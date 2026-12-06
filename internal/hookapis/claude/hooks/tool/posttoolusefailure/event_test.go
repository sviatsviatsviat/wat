package posttoolusefailure

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestDecode_PostToolUseFailure(t *testing.T) {
	hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"PostToolUseFailure","tool_name":"Bash","error":"timeout"}`)
}

func TestEncode_PostToolUseFailureContext(t *testing.T) {
	got := hooktest.EncodedObject(t, Context("retry with smaller input"), event.SuccessExit)
	hso := hooktest.FieldObject(t, got, "hookSpecificOutput")
	if hso["hookEventName"] != hookEventName {
		t.Fatalf("hookEventName = %v, want %q", hso["hookEventName"], hookEventName)
	}
	if hso["additionalContext"] != "retry with smaller input" {
		t.Fatalf("additionalContext = %v", hso["additionalContext"])
	}
}

func TestEncode_PostToolUseFailureBlock(t *testing.T) {
	out := hooktest.Encode(t, Block("unsafe failure output"), event.SuccessExit)
	got := hooktest.Object(t, out)
	if got["decision"] != "block" || got["reason"] != "unsafe failure output" {
		t.Fatalf("got %s", out)
	}
}
