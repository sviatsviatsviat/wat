package event

import (
	"encoding/json"
	"testing"
)

func TestStopActiveFields_wireFields(t *testing.T) {
	var got StopActiveFields
	err := json.Unmarshal([]byte(`{"stop_hook_active":true,"last_assistant_message":"done"}`), &got)
	if want := (StopActiveFields{StopHookActive: true, LastAssistantMessage: "done"}); err != nil || got != want {
		t.Fatalf("StopActiveFields = %+v, %v, want %+v", got, err, want)
	}
}
