package posttoolusefailure

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

func TestEncode_PostToolFailureContext(t *testing.T) {
	out := hooktest.Encode(t, Context("retry with smaller input"), event.WarnExit)
	if string(out) != "retry with smaller input" {
		t.Fatalf("stdout=%q", out)
	}
}

func TestDecode_PostToolUseFailure(t *testing.T) {
	ev, err := Event{}.Target().Decode([]byte(`{"hook_event_name":"PostToolUseFailure","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","tool_name":"bash","tool_input":{},"error":"timeout"}`))
	if err != nil {
		t.Fatal(err)
	}
	e := ev.(Event)
	if e.ErrorMessage() != "timeout" {
		t.Fatalf("PostToolUseFailure=%+v", e)
	}
}
