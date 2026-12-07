package posttooluse

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_PostToolUse(t *testing.T) {
	e := hooktest.Decode[Event](t, Event{}.Target(), `{"hook_event_name":"postToolUse","conversation_id":"c1","tool_name":"Read","tool_output":"contents","duration":100}`)
	if e.ToolOutput != "contents" || e.DurationMillis() != 100 {
		t.Fatalf("event=%+v", e)
	}
}

func TestDecode_PostToolUse_durationMs(t *testing.T) {
	e := hooktest.Decode[Event](t, Event{}.Target(), `{"hook_event_name":"postToolUse","conversation_id":"c1","tool_name":"Read","tool_output":"contents","duration_ms":50}`)
	if e.DurationMillis() != 50 {
		t.Fatalf("DurationMillis()=%d, want 50", e.DurationMillis())
	}
}
