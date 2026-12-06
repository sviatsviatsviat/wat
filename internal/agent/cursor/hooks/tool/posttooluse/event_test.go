package posttooluse

import (
	"testing"
)

func TestEncode_Noop(t *testing.T) {
	tests := []struct {
		name string
		out  Output
		want string
	}{
		{name: "empty", out: Noop()},
		{
			name: "replacement MCP output only",
			out:  Noop().WithUpdatedMCPOutput("rewritten"),
			want: `{"updated_mcp_tool_output":"rewritten"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, code, err := tt.out.Encode()
			if err != nil || code != 0 || string(body) != tt.want {
				t.Fatalf("Encode() = (%q, %d, %v), want (%q, 0, nil)", body, code, err, tt.want)
			}
			if tt.out.IsZero() != (tt.want == "") || tt.out.Stop() {
				t.Fatalf("IsZero() = %v, Stop() = %v", tt.out.IsZero(), tt.out.Stop())
			}
		})
	}
}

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

func TestDecode_PostToolUse(t *testing.T) {
	e := mustDecode[Event](t, `{"hook_event_name":"postToolUse","conversation_id":"c1","tool_name":"Read","tool_output":"contents","duration":100}`)
	if e.ToolOutput != "contents" || e.DurationMillis() != 100 {
		t.Fatalf("event=%+v", e)
	}
}

func TestDecode_PostToolUse_durationMs(t *testing.T) {
	e := mustDecode[Event](t, `{"hook_event_name":"postToolUse","conversation_id":"c1","tool_name":"Read","tool_output":"contents","duration_ms":50}`)
	if e.DurationMillis() != 50 {
		t.Fatalf("DurationMillis()=%d, want 50", e.DurationMillis())
	}
}
