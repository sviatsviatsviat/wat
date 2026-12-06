package userpromptsubmit

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestEncode_UserPromptBlock(t *testing.T) {
	out := hooktest.Encode(t, Block("blocked prompt"), event.SuccessExit)
	if !strings.Contains(string(out), `"decision":"block"`) || !strings.Contains(string(out), "blocked prompt") {
		t.Fatalf("bad output: %s", out)
	}
}

func TestDecode_UserPromptSubmit(t *testing.T) {
	hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"UserPromptSubmit","prompt":"hello"}`)
}

func TestEncode_Context(t *testing.T) {
	out := Context("more guidance")
	const want = `{"hookSpecificOutput":{"additionalContext":"more guidance","hookEventName":"UserPromptSubmit"}}`
	hooktest.AssertEncoded(t, out, want, event.SuccessExit)
	if out.Stop() {
		t.Fatal("context should allow later hooks to run")
	}
}

func TestEncode_Noop(t *testing.T) {
	hooktest.CheckNoopVariant(t, Noop(), Noop().WithSessionTitle("review"), "session title only", `{"hookSpecificOutput":{"hookEventName":"UserPromptSubmit","sessionTitle":"review"}}`)
}
