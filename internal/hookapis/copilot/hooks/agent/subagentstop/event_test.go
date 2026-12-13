package subagentstop

import (
	"testing"
)

const copilotSubagentStop = `{
  "hook_event_name": "SubagentStop",
  "session_id": "s",
  "timestamp": "2026-01-01T00:00:00Z",
  "cwd": "/w",
  "transcript_path": "/t",
  "agent_name": "task",
  "agent_display_name": "Task",
  "stop_reason": "end_turn",
  "last_assistant_message": "full final subagent response"
}`

func TestDecode_SubagentStop(t *testing.T) {
	target := Event{}.Target()
	if target.Agent != "copilot" || target.Event != "SubagentStop" {
		t.Fatalf("Target = %s/%s, want copilot/SubagentStop", target.Agent, target.Event)
	}
	ev, err := target.Decode([]byte(copilotSubagentStop))
	if err != nil {
		t.Fatal(err)
	}
	e, ok := ev.(Event)
	if !ok {
		t.Fatalf("got %T", ev)
	}
	if e.Name() != "task" || e.DisplayName() != "Task" {
		t.Fatalf("identity Name=%q DisplayName=%q", e.Name(), e.DisplayName())
	}
	if e.Reason() != "end_turn" || e.EventName() != hookEventName {
		t.Fatalf("Reason=%q EventName=%q", e.Reason(), e.EventName())
	}
	if e.LastAssistantMessage != "full final subagent response" {
		t.Fatalf("LastAssistantMessage=%q", e.LastAssistantMessage)
	}
}

func TestDecode_SubagentStop_withoutMessage(t *testing.T) {
	ev, err := Event{}.Target().Decode([]byte(`{"hook_event_name":"SubagentStop","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","transcript_path":"/t","agent_name":"task","stop_reason":"end_turn"}`))
	if err != nil {
		t.Fatal(err)
	}
	e, ok := ev.(Event)
	if !ok || e.LastAssistantMessage != "" {
		t.Fatalf("SubagentStop=%+v", ev)
	}
}
