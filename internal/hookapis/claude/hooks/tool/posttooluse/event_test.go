package posttooluse

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestDecode_PostToolUse(t *testing.T) {
	hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"PostToolUse","tool_name":"Read","tool_response":"file contents"}`)

	t.Run("context", func(t *testing.T) {
		got := hooktest.EncodedObject(t, Context("tool finished"), event.SuccessExit)
		hso := hooktest.FieldObject(t, got, "hookSpecificOutput")
		if hso["hookEventName"] != hookEventName {
			t.Fatalf("hookEventName = %v, want %q", hso["hookEventName"], hookEventName)
		}
		if hso["additionalContext"] != "tool finished" {
			t.Fatalf("additionalContext = %v", hso["additionalContext"])
		}
	})

	t.Run("block", func(t *testing.T) {
		out := hooktest.Encode(t, Block("unsafe output"), event.SuccessExit)
		got := hooktest.Object(t, out)
		if got["decision"] != "block" || got["reason"] != "unsafe output" {
			t.Fatalf("block fields = %s", out)
		}
		// Block-only responses put decision/reason at top level; no hookSpecificOutput.
		if _, ok := got["hookSpecificOutput"]; ok {
			t.Fatalf("unexpected hookSpecificOutput: %s", out)
		}
	})
}
