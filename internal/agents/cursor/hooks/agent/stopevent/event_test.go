package stopevent

import (
	"encoding/json"
	"testing"
)

func TestEvent_wireFields(t *testing.T) {
	var got Event
	err := json.Unmarshal([]byte(`{"status":"error","loop_count":1}`), &got)
	if got.Status != "error" || got.LoopCount != 1 || err != nil {
		t.Fatalf("Event = %+v, %v", got, err)
	}
}
