package sessionend

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode(t *testing.T) {
	e := hooktest.Decode[Event](t, Event{}.Target(), `{"session_id":"s","hook_event_name":"SessionEnd","reason":"clear"}`)
	if e.Reason != "clear" {
		t.Fatalf("Reason = %q, want clear", e.Reason)
	}
}
