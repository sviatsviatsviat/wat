package subagentstop

import "testing"

func TestDecode(t *testing.T) {
	target := Event{}.Target()
	if target.Agent != "claude" || target.Event != "SubagentStop" {
		t.Fatalf("Target = %s/%s, want claude/SubagentStop", target.Agent, target.Event)
	}
	decoded, err := target.Decode([]byte(`{"session_id":"s1","hook_event_name":"SubagentStop","agent_id":"a1","agent_type":"worker","stop_hook_active":true,"last_assistant_message":"done"}`))
	if err != nil {
		t.Fatal(err)
	}
	ev, ok := decoded.(Event)
	if !ok || ev.AgentID != "a1" || ev.AgentType != "worker" || !ev.StopHookActive || ev.LastAssistantMessage != "done" {
		t.Fatalf("Decode = %#v", decoded)
	}
}
