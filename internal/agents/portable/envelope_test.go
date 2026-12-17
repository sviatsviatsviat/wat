package portable

import "testing"

func TestNewEnvelope(t *testing.T) {
	got := NewEnvelope("claude", "Stop", "s1", "/repo", "/t.jsonl")
	want := Envelope{Agent: "claude", Name: "Stop", Session: "s1", Cwd: "/repo", TranscriptPath: "/t.jsonl"}
	if got != want {
		t.Fatalf("NewEnvelope() = %+v, want %+v", got, want)
	}
}
