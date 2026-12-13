package pretooluse

import (
	"bytes"
	"strings"
	"testing"
)

const copilotPreToolUse = `{
  "hook_event_name": "PreToolUse",
  "session_id": "s1",
  "timestamp": "2026-07-12T10:00:00Z",
  "cwd": "/w",
  "tool_name": "bash",
  "tool_input": {"command": "rm -rf /"}
}`

func TestDecode(t *testing.T) {
	target := Event{}.Target()
	if target.Agent != "copilot" || target.Event != "PreToolUse" {
		t.Fatalf("Target = %s/%s, want copilot/PreToolUse", target.Agent, target.Event)
	}
	ev, err := target.Decode([]byte(copilotPreToolUse))
	if err != nil {
		t.Fatal(err)
	}
	pre, ok := ev.(Event)
	if !ok || pre.SessionID != "s1" || pre.Cwd != "/w" {
		t.Fatalf("bad event: %+v", ev)
	}
	if pre.NativeToolName() != "bash" {
		t.Fatalf("tool = %q, want bash", pre.NativeToolName())
	}
}

func TestDecode_VSCodePreToolBash(t *testing.T) {
	raw := `{
  "hook_event_name": "PreToolUse",
  "session_id": "s1",
  "timestamp": "2026-07-12T10:00:00Z",
  "cwd": "/w",
  "tool_name": "Bash",
  "tool_input": {"command": "ls -la"}
}`
	ev, err := Event{}.Target().Decode([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	pre, ok := ev.(Event)
	if !ok || pre.NativeToolName() != "Bash" {
		t.Fatalf("ok = %v, tool = %q, want Bash", ok, pre.NativeToolName())
	}
}

func TestDecode_ToolInputNotAliased(t *testing.T) {
	raw := []byte(`{"hook_event_name":"PreToolUse","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","tool_name":"bash","tool_input":{"command":"ls"}}`)
	ev, err := Event{}.Target().Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	pre := ev.(Event)
	got := pre.ToolInput.Raw()
	got[0] = 'X'
	if bytes.Equal(pre.ToolInput.Raw(), got) {
		t.Fatal("ToolInput.Raw() did not return a defensive copy")
	}
}

func TestToolInput_AsBash(t *testing.T) {
	_, err := Event{}.Target().Decode([]byte(`{"hook_event_name":"PreToolUse","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","tool_name":"Bash","tool_input":{"command":"ls -la"}}`))
	if err != nil {
		t.Fatal(err)
	}
}

func TestDecode_PreToolUse_MissingToolName(t *testing.T) {
	_, err := Event{}.Target().Decode([]byte(`{"hook_event_name":"PreToolUse","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","toolName":"bash","toolArgs":{"command":"pwd"}}`))
	if err == nil {
		t.Fatal("expected decode error for camelCase tool fields")
	}
	if !strings.Contains(err.Error(), "tool_name is required") {
		t.Fatalf("err = %v", err)
	}
}
