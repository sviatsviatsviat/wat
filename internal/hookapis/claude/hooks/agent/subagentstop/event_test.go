package subagentstop

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_SubagentStop(t *testing.T) {
	ev := hooktest.Decode[Event](t, Event{}.Target(), `{"session_id":"s","hook_event_name":"SubagentStop","agent_id":"a1","agent_type":"worker","stop_hook_active":true,"last_assistant_message":"done"}`)
	if !ev.StopHookActive {
		t.Fatal("StopHookActive = false, want true")
	}
	if ev.LastAssistantMessage != "done" {
		t.Fatalf("LastAssistantMessage = %q, want done", ev.LastAssistantMessage)
	}
	if ev.AgentID != "a1" || ev.AgentType != "worker" {
		t.Fatalf("agent identity = %q/%q", ev.AgentID, ev.AgentType)
	}
}

func TestMerge_SubagentStopFollowUpsJoin(t *testing.T) {
	hooktest.AssertFollowUpsJoin(t, FollowUp, "reason", `"decision":"block"`)
}

func TestStop_FollowUpKeepsTheChainOnlyContinueFalseEndsIt(t *testing.T) {
	hooktest.AssertStops(t, FollowUp("more"), false)
}
