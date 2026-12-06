package sessionstart

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

func TestEncode_SessionStartEnv(t *testing.T) {
	out, code, err := Noop().
		WithEnv(map[string]string{"K": "V"}).
		WithAdditionalContext("ctx").Encode()
	if err != nil || code != 0 {
		t.Fatalf("encode: %v code=%d", err, code)
	}
	var got struct {
		Env      map[string]string `json:"env"`
		Ctx      string            `json:"additional_context"`
		Continue *bool             `json:"continue"`
		UserMsg  string            `json:"user_message"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got.Env["K"] != "V" || got.Ctx != "ctx" {
		t.Fatalf("bad output: %s", out)
	}
	if got.Continue != nil || got.UserMsg != "" {
		t.Fatalf("encode must not emit continue/user_message: %s", out)
	}
	if strings.Contains(string(out), "continue") || strings.Contains(string(out), "user_message") {
		t.Fatalf("encode must not emit continue/user_message keys: %s", out)
	}
}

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
				Envelope:          eventEnvelope("c1", "gpt", "/w"),
				IsBackgroundAgent: true,
			},
		},
		{
			name: "composer_mode agent",
			raw:  `{"hook_event_name":"sessionStart","conversation_id":"c1","model":"gpt","is_background_agent":false,"composer_mode":"agent","cwd":"/w"}`,
			want: Event{
				Envelope:          eventEnvelope("c1", "gpt", "/w"),
				IsBackgroundAgent: false,
				ComposerMode:      "agent",
			},
		},
		{
			name: "composer_mode ask",
			raw:  `{"hook_event_name":"sessionStart","conversation_id":"c2","model":"gpt","is_background_agent":false,"composer_mode":"ask","cwd":"/w"}`,
			want: Event{
				Envelope:     eventEnvelope("c2", "gpt", "/w"),
				ComposerMode: "ask",
			},
		},
		{
			name: "composer_mode edit",
			raw:  `{"hook_event_name":"sessionStart","conversation_id":"c3","model":"gpt","is_background_agent":false,"composer_mode":"edit","cwd":"/w"}`,
			want: Event{
				Envelope:     eventEnvelope("c3", "gpt", "/w"),
				ComposerMode: "edit",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hooktest.Decode[Event](t, Target(), tt.raw)
			if got.ConversationID != tt.want.ConversationID ||
				got.Model != tt.want.Model ||
				got.Cwd != tt.want.Cwd ||
				got.IsBackgroundAgent != tt.want.IsBackgroundAgent ||
				got.ComposerMode != tt.want.ComposerMode {
				t.Fatalf("event=%+v want=%+v", got, tt.want)
			}
		})
	}
}

func eventEnvelope(conversationID, model, cwd string) event.Envelope {
	return event.Envelope{
		ConversationID: conversationID,
		Model:          model,
		HookEventName:  "sessionStart",
		Cwd:            cwd,
	}
}

func TestMerge_SessionStart_contextJoins(t *testing.T) {
	merged := hooktest.Merge(t, Context("one"), Context("two"))
	hooktest.AssertEncoded(t, merged, `{"additional_context":"one\n\ntwo"}`, 0)
	hooktest.AssertStops(t, merged, false)
}
