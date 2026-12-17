package copilot

import (
	"encoding/json"
	"testing"
)

func TestEnvelope_wireFields(t *testing.T) {
	var got Envelope
	err := json.Unmarshal([]byte(`{"session_id":"s2","cwd":"/repo","transcript_path":"/tmp/t"}`), &got)
	if want := (Envelope{SessionID: "s2", Cwd: "/repo", TranscriptPath: "/tmp/t"}); err != nil || got != want {
		t.Fatalf("Envelope = %+v, %v, want %+v", got, err, want)
	}
}
