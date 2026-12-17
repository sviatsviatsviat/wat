package agentstop

import (
	"encoding/json"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/event"
)

const endTurn = "end_turn"

func TestEvent_wireFields(t *testing.T) {
	var got Event
	err := json.Unmarshal([]byte(`{"agent_name":"task","stop_reason":"end_turn","stop_hook_active":true}`), &got)
	if want := (Event{AgentIdentity: event.AgentIdentity{AgentName: "task"}, StopReason: endTurn, StopHookActive: true}); err != nil || got != want {
		t.Fatalf("Event = %+v, %v, want %+v", got, err, want)
	}
}

func TestEvent_IsSubagent(t *testing.T) {
	tests := []struct {
		name  string
		agent event.AgentIdentity
		want  bool
	}{
		{name: "no agent fields", want: false},
		{name: "an agent name", agent: event.AgentIdentity{AgentName: "task"}, want: true},
		{name: "a display name only", agent: event.AgentIdentity{AgentDisplayName: "Task"}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (Event{AgentIdentity: tt.agent}).IsSubagent(); got != tt.want {
				t.Fatalf("IsSubagent = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestEvent_Reason(t *testing.T) {
	if got := (Event{StopReason: endTurn}).Reason(); got != endTurn {
		t.Fatalf("Reason = %q, want %s", got, endTurn)
	}
}
