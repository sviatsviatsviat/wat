package pretooluse

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestToolInput_AsShell(t *testing.T) {
	_, err := Event{}.Target().Decode([]byte(`{"hook_event_name":"preToolUse","conversation_id":"c1","tool_name":"Shell","tool_input":{"command":"ls"},"tool_use_id":"t1"}`))
	if err != nil {
		t.Fatal(err)
	}
}

func TestDecode_PreToolUse(t *testing.T) {
	e := hooktest.Decode[Event](t, Event{}.Target(), `{"hook_event_name":"preToolUse","conversation_id":"c1","tool_name":"Shell","tool_input":{"command":"ls"},"tool_use_id":"t1","agent_message":"Installing dependencies..."}`)
	if e.ShellCommand() != "ls" {
		t.Fatalf("ShellCommand=%q", e.ShellCommand())
	}
}

func TestEncode_PreToolUseAsk_schemaAcceptedNotEnforced(t *testing.T) {
	out := hooktest.Encode(t, event.AskPermission("confirm with user"), 0)
	got := string(out)
	if !strings.Contains(got, `"permission":"ask"`) {
		t.Fatalf("Ask must still encode schema-accepted ask: %s", got)
	}
	if !strings.Contains(got, `"agent_message":"confirm with user"`) {
		t.Fatalf("missing agent_message: %s", got)
	}
}

func TestDecode_PreToolUse_InvalidJSON(t *testing.T) {
	raw := []byte(`{"hook_event_name":"preToolUse","conversation_id":"c1","tool_name":123}`)
	hooktest.AssertDecodeError(t, Event{}.Target(), raw)
}

func TestTargetDecode_missingToolNameIsAnError(t *testing.T) {
	hooktest.AssertDecodeError(t, Event{}.Target(), []byte(`{"hook_event_name":"preToolUse","conversation_id":"c1"}`))
}

func TestResultHook_PreToolUse(t *testing.T) {
	hooktest.AssertResultHook[Event, *Output](t, Event{}.Target(), `{"hook_event_name":"preToolUse","tool_name":"Shell","tool_input":{"command":"ls"}}`, &Output{})
}
