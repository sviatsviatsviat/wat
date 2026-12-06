package instructionsloaded

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

func TestDecode_InstructionsLoaded(t *testing.T) {
	mustDecode[Event](t, `{"session_id":"s","hook_event_name":"InstructionsLoaded","file_path":"/f","memory_type":"Project","load_reason":"session_start"}`, event.InstructionsLoaded)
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
