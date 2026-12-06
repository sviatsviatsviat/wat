package notification

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestDecode_Notification(t *testing.T) {
	hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"Notification","notification_type":"idle_prompt","message":"waiting"}`)

	got := hooktest.EncodedObject(t, Context("idle note"), event.SuccessExit)
	hso := hooktest.FieldObject(t, got, "hookSpecificOutput")
	if hso["hookEventName"] != hookEventName {
		t.Fatalf("hookEventName = %v, want %q", hso["hookEventName"], hookEventName)
	}
	if hso["additionalContext"] != "idle note" {
		t.Fatalf("additionalContext = %v", hso["additionalContext"])
	}
}

func TestMerge_Common_continueFalseStops(t *testing.T) {
	a := Context("a")
	b := Context("").WithContinue(false)
	merged, _, err := a.Merge(b)
	if err != nil {
		t.Fatal(err)
	}
	if !merged.Stop() {
		t.Fatal("continue false should stop")
	}
}
