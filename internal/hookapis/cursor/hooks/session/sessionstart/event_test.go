package sessionstart

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

func TestDecode_SessionStart(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want Event
	}{
		{
			name: "background without composer_mode",
			raw:  `{"hook_event_name":"sessionStart","conversation_id":"c1","model":"gpt","is_background_agent":true,"cwd":"/w"}`,
			want: Event{
				Envelope:          eventEnvelope("c1"),
				IsBackgroundAgent: true,
			},
		},
		{
			name: "composer_mode agent",
			raw:  `{"hook_event_name":"sessionStart","conversation_id":"c1","model":"gpt","is_background_agent":false,"composer_mode":"agent","cwd":"/w"}`,
			want: Event{
				Envelope:          eventEnvelope("c1"),
				IsBackgroundAgent: false,
			},
		},
		{
			name: "composer_mode ask",
			raw:  `{"hook_event_name":"sessionStart","conversation_id":"c2","model":"gpt","is_background_agent":false,"composer_mode":"ask","cwd":"/w"}`,
			want: Event{
				Envelope: eventEnvelope("c2"),
			},
		},
		{
			name: "composer_mode edit",
			raw:  `{"hook_event_name":"sessionStart","conversation_id":"c3","model":"gpt","is_background_agent":false,"composer_mode":"edit","cwd":"/w"}`,
			want: Event{
				Envelope: eventEnvelope("c3"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hooktest.Decode[Event](t, Event{}.Target(), tt.raw)
			if got.ConversationID != tt.want.ConversationID || got.Model != tt.want.Model || got.Cwd != tt.want.Cwd || got.IsBackgroundAgent != tt.want.IsBackgroundAgent {
				t.Fatalf("got %q %q %q %v, want %+v", got.ConversationID, got.Model, got.Cwd, got.IsBackgroundAgent, tt.want)
			}
		})
	}
}

func eventEnvelope(conversationID string) event.Envelope {
	return event.Envelope{
		ConversationID: conversationID,
		Model:          "gpt",
		Cwd:            "/w",
	}
}

func TestMerge_SessionStart_contextJoins(t *testing.T) {
	merged := hooktest.Merge(t, Context("one"), Context("two"))
	hooktest.AssertEncoded(t, merged, `{"additional_context":"one\n\ntwo"}`, 0)
	hooktest.AssertStops(t, merged, false)
}
