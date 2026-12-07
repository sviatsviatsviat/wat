package precompact

import (
	"testing"
)

func TestDecode_PreCompact(t *testing.T) {
	ev, err := Event{}.Target().Decode([]byte(`{"hook_event_name":"PreCompact","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","trigger":"auto","custom_instructions":"keep"}`))
	if err != nil {
		t.Fatal(err)
	}
	e, ok := ev.(Event)
	if !ok || e.Instructions() != "keep" || e.EventName() != hookEventName {
		t.Fatalf("PreCompact=%+v", ev)
	}
}
