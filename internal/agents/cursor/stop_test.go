package cursor

import (
	"encoding/json"
	"testing"
)

func TestStopEvent_wireFields(t *testing.T) {
	var got StopEvent
	err := json.Unmarshal([]byte(`{"status":"error","loop_count":1}`), &got)
	if got.Status != "error" || got.LoopCount != 1 || err != nil {
		t.Fatalf("StopEvent = %+v, %v", got, err)
	}
}

func TestEncodeFollowUpMessage(t *testing.T) {
	// An empty follow-up is silent.
	for message, want := range map[string]string{"retry": `{"followup_message":"retry"}`, "": ""} {
		body, exit, err := encodeFollowUpMessage(Stop.Output(message))
		if string(body) != want || exit != 0 || err != nil {
			t.Errorf("encodeFollowUpMessage(%q) = (%s, %d, %v), want %q", message, body, exit, err, want)
		}
	}
}
