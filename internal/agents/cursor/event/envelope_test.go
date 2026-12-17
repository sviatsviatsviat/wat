package event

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
