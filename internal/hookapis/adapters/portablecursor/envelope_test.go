package portablecursor

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

func TestEnvelope(t *testing.T) {
	path := "/t.jsonl"
	tests := []struct {
		name string
		in   event.Envelope
		want model.Envelope
	}{
		{
			name: "the conversation is the session",
			in:   event.Envelope{ConversationID: "c1", SessionID: "s1", Cwd: "/w", TranscriptPath: &path},
			want: model.Envelope{Agent: agentCursor, Name: stopName, Session: "c1", Cwd: "/w", TranscriptPath: path},
		},
		{
			name: "without a conversation the session ID is",
			in:   event.Envelope{SessionID: "s1"},
			want: model.Envelope{Agent: agentCursor, Name: stopName, Session: "s1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := envelope(tt.in, common.Target{Event: stopName}); got != tt.want {
				t.Fatalf("envelope = %+v, want %+v", got, tt.want)
			}
		})
	}
}
