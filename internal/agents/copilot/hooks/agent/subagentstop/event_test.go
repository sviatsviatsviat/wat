package subagentstop

import (
	"encoding/json"
	"testing"
)

func TestEvent_wireFields(t *testing.T) {
	var got Event
	err := json.Unmarshal([]byte(`{"stop_reason":"end_turn","last_assistant_message":"final answer"}`), &got)
	if got.Reason() != "end_turn" || got.LastAssistantMessage != "final answer" || err != nil {
		t.Fatalf("Event = %+v, %v", got, err)
	}
}
