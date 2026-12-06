package userpromptexpansion

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestDecode_UserPromptExpansion(t *testing.T) {
	hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"UserPromptExpansion","expansion_type":"slash_command","command_name":"foo"}`)
}

func TestEncode_UserPromptExpansionBlock(t *testing.T) {
	out := hooktest.Encode(t, claude.BlockDecision(Target(), "blocked expansion"), event.SuccessExit)
	if !strings.Contains(string(out), `"decision":"block"`) || !strings.Contains(string(out), "blocked expansion") {
		t.Fatalf("got %s", out)
	}
}

func TestEncode_Context(t *testing.T) {
	out := claude.ContextDecision(Target(), "more guidance")
	const want = `{"hookSpecificOutput":{"additionalContext":"more guidance","hookEventName":"UserPromptExpansion"}}`
	hooktest.AssertEncoded(t, out, want, event.SuccessExit)
	if out.Stop() {
		t.Fatal("context should allow later hooks to run")
	}
}
