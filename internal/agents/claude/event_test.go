package claude

import (
	"encoding/json"
	"testing"
)

func TestEnvelope_wireFields(t *testing.T) {
	var got Envelope
	err := json.Unmarshal([]byte(`{"session_id":"s1","transcript_path":"/t.jsonl","cwd":"/w","agent_id":"a1","agent_type":"worker"}`), &got)
	if want := (Envelope{SessionID: "s1", TranscriptPath: "/t.jsonl", Cwd: "/w", AgentID: "a1", AgentType: "worker"}); err != nil || got != want {
		t.Fatalf("Envelope = %+v, %v, want %+v", got, err, want)
	}
}

func TestStopActiveFields_wireFields(t *testing.T) {
	var got StopActiveFields
	err := json.Unmarshal([]byte(`{"stop_hook_active":true,"last_assistant_message":"done"}`), &got)
	if want := (StopActiveFields{StopHookActive: true, LastAssistantMessage: "done"}); err != nil || got != want {
		t.Fatalf("StopActiveFields = %+v, %v, want %+v", got, err, want)
	}
}
