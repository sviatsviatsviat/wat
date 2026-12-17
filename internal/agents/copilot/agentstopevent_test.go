package copilot

import (
	"encoding/json"
	"testing"
)

const (
	endTurn   = "end_turn"
	taskAgent = "task"
)

func TestAgentStopEvent_wireFields(t *testing.T) {
	var got AgentStopEvent
	err := json.Unmarshal([]byte(`{"agent_name":"task","stop_reason":"end_turn","stop_hook_active":true}`), &got)
	if want := (AgentStopEvent{AgentIdentity: AgentIdentity{AgentName: taskAgent}, StopReason: endTurn, StopHookActive: true}); err != nil || got != want {
		t.Fatalf("AgentStopEvent = %+v, %v, want %+v", got, err, want)
	}
}

func TestAgentStopEvent_IsSubagent(t *testing.T) {
	tests := []struct {
		name  string
		agent AgentIdentity
		want  bool
	}{
		{name: "no agent fields", want: false},
		{name: "an agent name", agent: AgentIdentity{AgentName: taskAgent}, want: true},
		{name: "a display name only", agent: AgentIdentity{AgentDisplayName: "Task"}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (AgentStopEvent{AgentIdentity: tt.agent}).IsSubagent(); got != tt.want {
				t.Fatalf("IsSubagent = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestAgentStopEvent_Reason(t *testing.T) {
	if got := (AgentStopEvent{StopReason: endTurn}).Reason(); got != endTurn {
		t.Fatalf("Reason = %q, want %s", got, endTurn)
	}
}
