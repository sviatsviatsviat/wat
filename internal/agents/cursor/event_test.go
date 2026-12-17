package cursor

import (
	"encoding/json"
	"testing"
)

func TestEnvelope_wireFields(t *testing.T) {
	var got Envelope
	err := json.Unmarshal([]byte(`{"conversation_id":"c1","transcript_path":null,"cwd":"/w","session_id":"s1"}`), &got)
	if got.ConversationID != "c1" || got.TranscriptPath != nil || got.Cwd != "/w" || got.SessionID != "s1" || err != nil {
		t.Fatalf("Envelope = %+v, %v, want a null transcript path to be nil", got, err)
	}
}

func TestSubagentFields_wireFields(t *testing.T) {
	var got SubagentFields
	err := json.Unmarshal([]byte(`{"subagent_id":"sa1","subagent_type":"explore","task":"Explore"}`), &got)
	if want := (SubagentFields{SubagentID: "sa1", SubagentType: "explore", Task: "Explore"}); err != nil || got != want {
		t.Fatalf("SubagentFields = %+v, %v, want %+v", got, err, want)
	}
}
