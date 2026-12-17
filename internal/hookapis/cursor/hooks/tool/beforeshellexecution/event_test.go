package beforeshellexecution

import (
	"encoding/json"
	"testing"
)

func TestEvent_wireFields(t *testing.T) {
	var got Event
	err := json.Unmarshal([]byte(`{"command":"ls -la"}`), &got)
	if got.Command != "ls -la" || err != nil {
		t.Fatalf("Event = %+v, %v", got, err)
	}
}
