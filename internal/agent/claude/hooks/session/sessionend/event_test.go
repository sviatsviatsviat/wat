package sessionend

import (
	"testing"
)

func TestDecode(t *testing.T) {
	ev, err := Target().Decode([]byte(`{"session_id":"s","hook_event_name":"SessionEnd","reason":"clear"}`))
	if err != nil {
		t.Fatal(err)
	}
	typed, ok := ev.(Event)
	if !ok {
		t.Fatalf("got %T", ev)
	}
	if typed.EventName() != hookEventName || typed.Reason != "clear" {
		t.Fatalf("%+v", typed)
	}
}
