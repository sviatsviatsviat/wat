package precompact

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestDecode_PreCompact(t *testing.T) {
	hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"PreCompact","trigger":"manual","custom_instructions":"keep tests"}`)
}

func TestEncode_PreCompactBlock(t *testing.T) {
	out := hooktest.Encode(t, claude.BlockDecision(Target(), "do not compact"), event.SuccessExit)
	got := hooktest.Object(t, out)
	if got["decision"] != "block" || got["reason"] != "do not compact" {
		t.Fatalf("got %s", out)
	}
}

func TestEncode_Context(t *testing.T) {
	out := claude.ContextDecision(Target(), "more guidance")
	const want = `{"hookSpecificOutput":{"additionalContext":"more guidance","hookEventName":"PreCompact"}}`
	hooktest.AssertEncoded(t, out, want, event.SuccessExit)
	if out.Stop() {
		t.Fatal("context should allow later hooks to run")
	}
}
