package event

import (
	"encoding/json"
	"testing"
)

func TestSubagentFields_wireFields(t *testing.T) {
	var got SubagentFields
	err := json.Unmarshal([]byte(`{"subagent_id":"sa1","subagent_type":"explore","task":"Explore"}`), &got)
	if want := (SubagentFields{SubagentID: "sa1", SubagentType: "explore", Task: "Explore"}); err != nil || got != want {
		t.Fatalf("SubagentFields = %+v, %v, want %+v", got, err, want)
	}
}
