package copilot

import (
	"encoding/json"
	"testing"
)

func TestAgentIdentity_wireFields(t *testing.T) {
	var got AgentIdentity
	err := json.Unmarshal([]byte(`{"agent_name":"task","agent_display_name":"Task"}`), &got)
	if got.Name() != taskAgent || got.DisplayName() != "Task" || err != nil {
		t.Fatalf("AgentIdentity = %+v, %v", got, err)
	}
}
