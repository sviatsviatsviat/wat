package portablecursor

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"

	"github.com/sviatsviatsviat/wat/internal/agents/cursor"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func TestEnvelope(t *testing.T) {
	path := "/t.jsonl"
	tests := []struct {
		name string
		in   cursor.Envelope
		want portable.Envelope
	}{
		{
			name: "the conversation is the session",
			in:   cursor.Envelope{ConversationID: "c1", SessionID: "s1", Cwd: "/w", TranscriptPath: &path},
			want: portable.Envelope{Agent: agentCursor, Name: stopName, Session: "c1", Cwd: "/w", TranscriptPath: path},
		},
		{
			name: "without a conversation the session ID is",
			in:   cursor.Envelope{SessionID: "s1"},
			want: portable.Envelope{Agent: agentCursor, Name: stopName, Session: "s1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := envelope(tt.in, hooks.Target{Event: stopName}); got != tt.want {
				t.Fatalf("envelope = %+v, want %+v", got, tt.want)
			}
		})
	}
}
