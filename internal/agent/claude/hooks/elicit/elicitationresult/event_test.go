package elicitationresult

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

func TestDecode_ElicitationResult(t *testing.T) {
	ev := mustDecode[Event](t, `{
		"session_id":"s",
		"hook_event_name":"ElicitationResult",
		"mcp_server_name":"my-mcp-server",
		"action":"accept",
		"content":{"username":"alice"},
		"mode":"form",
		"elicitation_id":"elicit-123"
	}`, hookEventName)
	if ev.MCPServerName != "my-mcp-server" {
		t.Fatalf("MCPServerName = %q", ev.MCPServerName)
	}
	if ev.Action != "accept" {
		t.Fatalf("Action = %q", ev.Action)
	}
	if ev.Mode != "form" {
		t.Fatalf("Mode = %q", ev.Mode)
	}
	if ev.ElicitationID != "elicit-123" {
		t.Fatalf("ElicitationID = %q", ev.ElicitationID)
	}
	if string(ev.Content) != `{"username":"alice"}` {
		t.Fatalf("Content = %s", ev.Content)
	}
}

func TestEncode_Actions(t *testing.T) {
	tests := []struct {
		action string
		build  func() Output
		stop   bool
	}{
		{action: "accept", build: Accept},
		{action: "decline", build: Decline, stop: true},
		{action: "cancel", build: Cancel, stop: true},
	}
	for _, tt := range tests {
		t.Run(tt.action, func(t *testing.T) {
			out := tt.build()
			body, code, err := out.Encode()
			want := `{"hookSpecificOutput":{"action":"` + tt.action + `","hookEventName":"ElicitationResult"}}`
			if err != nil || code != event.SuccessExit || string(body) != want {
				t.Fatalf("Encode() = (%q, %d, %v), want (%q, %d, nil)", body, code, err, want, event.SuccessExit)
			}
			if got := out.Stop(); got != tt.stop {
				t.Fatalf("Stop() = %v, want %v", got, tt.stop)
			}
		})
	}
}

func mustDecode[E any](t *testing.T, raw, wantName string) E {
	t.Helper()
	ev, err := Target().Decode([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if ev.EventName() != wantName {
		t.Fatalf("EventName() = %q, want %q", ev.EventName(), wantName)
	}
	typed, ok := ev.(E)
	if !ok {
		t.Fatalf("want %T, got %T", *new(E), ev)
	}
	return typed
}
