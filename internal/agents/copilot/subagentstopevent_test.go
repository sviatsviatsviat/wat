package copilot

import (
	"encoding/json"
	"testing"
)

func TestSubagentStopEvent_wireFields(t *testing.T) {
	var got SubagentStopEvent
	err := json.Unmarshal([]byte(`{"stop_reason":"end_turn","last_assistant_message":"final answer"}`), &got)
	if got.Reason() != "end_turn" || got.LastAssistantMessage != "final answer" || err != nil {
		t.Fatalf("SubagentStopEvent = %+v, %v", got, err)
	}
}
