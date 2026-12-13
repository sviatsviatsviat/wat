package pretooluse

import (
	"strings"
	"testing"
)

func TestDecode(t *testing.T) {
	target := Event{}.Target()
	if target.Agent != "claude" || target.Event != "PreToolUse" {
		t.Fatalf("Target = %s/%s, want claude/PreToolUse", target.Agent, target.Event)
	}
	decoded, err := target.Decode([]byte(`{"session_id":"s1","transcript_path":"/t.jsonl","cwd":"/w","hook_event_name":"PreToolUse","tool_name":"Bash","tool_use_id":"tu_1","tool_input":{"command":"ls"}}`))
	if err != nil {
		t.Fatal(err)
	}
	ev, ok := decoded.(Event)
	if !ok || ev.SessionID != "s1" || ev.TranscriptPath != "/t.jsonl" || ev.Cwd != "/w" {
		t.Fatalf("Decode = %#v", decoded)
	}
	if input := string(ev.ToolInput.Raw()); ev.ToolName != "Bash" || ev.ToolUseID != "tu_1" || input != `{"command":"ls"}` {
		t.Fatalf("tool = %q, %q, %s", ev.ToolName, ev.ToolUseID, input)
	}
}

func TestDecode_missingToolName(t *testing.T) {
	event, err := Event{}.Target().Decode([]byte(`{"hook_event_name":"PreToolUse","session_id":"s1"}`))
	if event != nil || err == nil || !strings.Contains(err.Error(), "tool_name is required") {
		t.Fatalf("Decode = (%v, %v), want an error naming tool_name", event, err)
	}
}
