package pretooluse

import (
	"strings"
	"testing"
)

func TestDecode(t *testing.T) {
	target := Event{}.Target()
	if target.Agent != "cursor" || target.Event != "preToolUse" {
		t.Fatalf("Target = %s/%s, want cursor/preToolUse", target.Agent, target.Event)
	}
	decoded, err := target.Decode([]byte(`{"hook_event_name":"preToolUse","conversation_id":"c1","tool_name":"Shell","tool_input":{"command":"ls"},"tool_use_id":"t1"}`))
	if err != nil {
		t.Fatal(err)
	}
	ev, ok := decoded.(Event)
	if !ok || ev.ConversationID != "c1" || ev.ToolName != "Shell" || ev.ToolUseID != "t1" || ev.ShellCommand() != "ls" {
		t.Fatalf("Decode = %#v", decoded)
	}
}

func TestDecode_missingToolName(t *testing.T) {
	event, err := Event{}.Target().Decode([]byte(`{"hook_event_name":"preToolUse","conversation_id":"c1"}`))
	if event != nil || err == nil || !strings.Contains(err.Error(), "tool_name is required") {
		t.Fatalf("Decode = (%v, %v), want an error naming tool_name", event, err)
	}
}
