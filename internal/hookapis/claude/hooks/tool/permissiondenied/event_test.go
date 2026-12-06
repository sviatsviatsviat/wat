package permissiondenied

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestDecode_PermissionDenied(t *testing.T) {
	hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"PermissionDenied","tool_name":"Bash"}`)

	if !(output{}).IsZero() {
		t.Fatal("empty permission denied output should be zero")
	}
	retry := Retry()
	if retry.IsZero() {
		t.Fatal("Retry() should be non-zero")
	}

	got := hooktest.EncodedObject(t, retry, event.SuccessExit)
	hso := hooktest.FieldObject(t, got, "hookSpecificOutput")
	if hso["hookEventName"] != hookEventName {
		t.Fatalf("hookEventName = %v, want %q", hso["hookEventName"], hookEventName)
	}
	if hso["retry"] != true {
		t.Fatalf("retry = %v", hso["retry"])
	}
}
