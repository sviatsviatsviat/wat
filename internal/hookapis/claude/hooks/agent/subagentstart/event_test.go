package subagentstart

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestDecode_SubagentStart(t *testing.T) {
	hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"SubagentStart","agent_id":"a1","agent_type":"reviewer"}`)
}

func TestEncode_Context(t *testing.T) {
	out := Context("more guidance")
	const want = `{"hookSpecificOutput":{"additionalContext":"more guidance","hookEventName":"SubagentStart"}}`
	hooktest.AssertEncoded(t, out, want, event.SuccessExit)
	if out.Stop() {
		t.Fatal("context should allow later hooks to run")
	}
}
