package userpromptsubmitted

import (
	"testing"
)

func TestDecode_UserPromptSubmitted(t *testing.T) {
	ev, err := Event{}.Target().Decode([]byte(`{"hook_event_name":"UserPromptSubmit","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","prompt":"hello"}`))
	if err != nil {
		t.Fatal(err)
	}
	e, ok := ev.(Event)
	if !ok || e.Prompt != "hello" || e.EventName() != hookEventName {
		t.Fatalf("UserPromptSubmitted=%+v", ev)
	}
}
