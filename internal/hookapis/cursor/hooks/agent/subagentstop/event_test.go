package subagentstop

import "testing"

func TestDecode(t *testing.T) {
	target := Event{}.Target()
	if target.Agent != "cursor" || target.Event != "subagentStop" {
		t.Fatalf("Target = %s/%s, want cursor/subagentStop", target.Agent, target.Event)
	}
	decoded, err := target.Decode([]byte(`{"hook_event_name":"subagentStop","conversation_id":"c1","subagent_id":"sa1","subagent_type":"explore","task":"Explore","status":"completed","summary":"done","loop_count":2,"agent_transcript_path":"/t.txt"}`))
	if err != nil {
		t.Fatal(err)
	}
	ev, ok := decoded.(Event)
	if !ok || ev.SubagentID != "sa1" || ev.SubagentType != "explore" || ev.Task != "Explore" {
		t.Fatalf("Decode = %#v", decoded)
	}
	if ev.Status != "completed" || ev.Summary != "done" || ev.LoopCount != 2 || ev.AgentTranscriptPath == nil || *ev.AgentTranscriptPath != "/t.txt" {
		t.Fatalf("Decode = %#v", decoded)
	}
}

func TestDecode_nullTranscript(t *testing.T) {
	decoded, err := Event{}.Target().Decode([]byte(`{"hook_event_name":"subagentStop","conversation_id":"c1","status":"aborted","agent_transcript_path":null}`))
	if err != nil {
		t.Fatal(err)
	}
	if ev, ok := decoded.(Event); !ok || ev.AgentTranscriptPath != nil {
		t.Fatalf("Decode = %#v, want no transcript path", decoded)
	}
}
