package agentstop

import (
	"testing"
)

const (
	endTurnReason = "end_turn"
)

const copilotVSCodeStop = `{
  "hook_event_name": "Stop",
  "session_id": "s2",
  "timestamp": "2026-07-12T10:00:00Z",
  "cwd": "/w",
  "transcript_path": "/tmp/t",
  "stop_reason": "end_turn",
  "stop_hook_active": false
}`

func TestDecode_VSCodeStop(t *testing.T) {
	target := Event{}.Target()
	if target.Agent != "copilot" || target.Event != "Stop" {
		t.Fatalf("Target = %s/%s, want copilot/Stop", target.Agent, target.Event)
	}
	ev, err := target.Decode([]byte(copilotVSCodeStop))
	if err != nil {
		t.Fatal(err)
	}
	stop, ok := ev.(Event)
	if !ok {
		t.Fatalf("got %T", ev)
	}
	if stop.EventName() != hookEventName {
		t.Fatalf("EventName=%q", stop.EventName())
	}
	if stop.Reason() != endTurnReason {
		t.Fatalf("Reason=%q", stop.Reason())
	}
	if stop.TranscriptPath != "/tmp/t" {
		t.Fatalf("TranscriptPath=%q", stop.TranscriptPath)
	}
	if stop.StopHookActive {
		t.Fatalf("StopHookActive=%v, want false", stop.StopHookActive)
	}
}

func TestDecode_VSCodeStopWithAgentScope(t *testing.T) {
	raw := `{
  "hook_event_name": "Stop",
  "session_id": "s2",
  "timestamp": "2026-07-12T10:00:00Z",
  "cwd": "/w",
  "agent_name": "task",
  "stop_reason": "end_turn"
}`
	ev, err := Event{}.Target().Decode([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	stop, ok := ev.(Event)
	if !ok {
		t.Fatalf("got %T, want Event", ev)
	}
	if stop.EventName() != hookEventName {
		t.Fatalf("EventName=%q", stop.EventName())
	}
	if !stop.IsSubagent() || stop.Name() != "task" {
		t.Fatalf("IsSubagent/Name = %v %q", stop.IsSubagent(), stop.Name())
	}
}

func TestDecode_AgentStop(t *testing.T) {
	ev, err := Event{}.Target().Decode([]byte(`{"hook_event_name":"Stop","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","transcript_path":"/t","stop_reason":"end_turn"}`))
	if err != nil {
		t.Fatal(err)
	}
	e := ev.(Event)
	if e.Reason() != endTurnReason || e.IsSubagent() || e.StopHookActive {
		t.Fatalf("AgentStop=%+v", e)
	}
}

func TestDecode_AgentStopWithAgentScope(t *testing.T) {
	ev, err := Event{}.Target().Decode([]byte(`{"hook_event_name":"Stop","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","transcript_path":"/t","agent_name":"task","stop_reason":"end_turn","stop_hook_active":true}`))
	if err != nil {
		t.Fatal(err)
	}
	e := ev.(Event)
	if !e.IsSubagent() || e.Name() != "task" || !e.StopHookActive {
		t.Fatalf("AgentStop=%+v", e)
	}
}

func TestDecode_AgentStopStopHookActive(t *testing.T) {
	ev, err := Event{}.Target().Decode([]byte(`{"hook_event_name":"Stop","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","transcript_path":"/t","stop_reason":"end_turn","stop_hook_active":true}`))
	if err != nil {
		t.Fatal(err)
	}
	e := ev.(Event)
	if !e.StopHookActive || e.Reason() != endTurnReason || e.IsSubagent() {
		t.Fatalf("AgentStop=%+v", e)
	}
}
