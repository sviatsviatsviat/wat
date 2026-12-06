package configchange

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestDecode_ConfigChange(t *testing.T) {
	ev := hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"ConfigChange","source":"user_settings","file_path":"/Users/me/.claude/settings.json"}`)
	if ev.Source != "user_settings" {
		t.Fatalf("Source = %q", ev.Source)
	}
	if ev.FilePath != "/Users/me/.claude/settings.json" {
		t.Fatalf("FilePath = %q", ev.FilePath)
	}
}

func TestEncode_ConfigChangeBlock(t *testing.T) {
	out := hooktest.Encode(t, claude.BlockDecision(Target(), "reject settings"), event.SuccessExit)
	got := hooktest.Object(t, out)
	if got["decision"] != "block" || got["reason"] != "reject settings" {
		t.Fatalf("got %s", out)
	}
}

func TestEncode_Context(t *testing.T) {
	out := claude.ContextDecision(Target(), "more guidance")
	const want = `{"hookSpecificOutput":{"additionalContext":"more guidance","hookEventName":"ConfigChange"}}`
	hooktest.AssertEncoded(t, out, want, event.SuccessExit)
	if out.Stop() {
		t.Fatal("context should allow later hooks to run")
	}
}
