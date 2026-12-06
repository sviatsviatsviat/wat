package aftermcpexecution

import (
	"testing"
)

func mustDecode[E any](t *testing.T, raw string) E {
	t.Helper()
	ev, err := Target().Decode([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if ev.EventName() == "" {
		t.Fatal("EventName empty")
	}
	typed, ok := ev.(E)
	if !ok {
		t.Fatalf("want %T, got %T", *new(E), ev)
	}
	return typed
}

func TestDecode_AfterMCPExecution(t *testing.T) {
	e := mustDecode[Event](t, `{"hook_event_name":"afterMCPExecution","conversation_id":"c1","tool_name":"MCP:browser_navigate","tool_input":{"url":"https://example.com"},"result_json":"{\"ok\":true}","duration":42}`)
	if e.ToolName != "MCP:browser_navigate" {
		t.Fatalf("ToolName = %q", e.ToolName)
	}
	if e.ResultJSON != `{"ok":true}` {
		t.Fatalf("ResultJSON = %q", e.ResultJSON)
	}
	if e.DurationMillis() != 42 {
		t.Fatalf("DurationMillis = %d", e.DurationMillis())
	}
	if string(e.ToolInput.Raw()) == "" {
		t.Fatal("ToolInput should bind tool_input")
	}
}

func TestDecode_AfterMCPExecution_durationMs(t *testing.T) {
	e := mustDecode[Event](t, `{
		"hook_event_name":"afterMCPExecution",
		"conversation_id":"c1",
		"tool_name":"MCP:x",
		"result_json":"{}",
		"duration_ms":50
	}`)
	if e.DurationMillis() != 50 {
		t.Fatalf("DurationMillis()=%d, want 50", e.DurationMillis())
	}
}
