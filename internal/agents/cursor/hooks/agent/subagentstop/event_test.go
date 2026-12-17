package subagentstop

import (
	"encoding/json"
	"testing"
)

func TestEvent_wireFields(t *testing.T) {
	tests := []struct {
		name, raw string
		wantPath  string
	}{
		{name: "a transcript path", raw: `{"status":"completed","summary":"done","loop_count":2,"agent_transcript_path":"/t.txt"}`, wantPath: "/t.txt"},
		{name: "a null transcript path", raw: `{"status":"aborted","agent_transcript_path":null}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Event
			if err := json.Unmarshal([]byte(tt.raw), &got); err != nil {
				t.Fatal(err)
			}
			if (got.AgentTranscriptPath == nil) != (tt.wantPath == "") || (got.AgentTranscriptPath != nil && *got.AgentTranscriptPath != tt.wantPath) {
				t.Fatalf("AgentTranscriptPath = %v, want %q", got.AgentTranscriptPath, tt.wantPath)
			}
		})
	}
}

func TestEvent_wireFields_status(t *testing.T) {
	var got Event
	err := json.Unmarshal([]byte(`{"status":"completed","summary":"done","loop_count":2}`), &got)
	if got.Status != "completed" || got.Summary != "done" || got.LoopCount != 2 || err != nil {
		t.Fatalf("Event = %+v, %v", got, err)
	}
}
