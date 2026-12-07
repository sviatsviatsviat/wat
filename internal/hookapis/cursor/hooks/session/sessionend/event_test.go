package sessionend

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_SessionEnd(t *testing.T) {
	e := hooktest.Decode[Event](t, Event{}.Target(), `{
		"hook_event_name":"sessionEnd",
		"conversation_id":"c1",
		"session_id":"s1",
		"reason":"error",
		"duration_ms":45000,
		"is_background_agent":true,
		"final_status":"failed",
		"error_message":"composer crashed"
	}`)

	if e.ConversationID != "c1" {
		t.Errorf("ConversationID = %q, want c1", e.ConversationID)
	}
	if e.SessionID != "s1" {
		t.Errorf("SessionID = %q, want s1", e.SessionID)
	}
	if e.Reason != "error" {
		t.Errorf("Reason = %q, want error", e.Reason)
	}
	if !e.IsBackgroundAgent {
		t.Error("IsBackgroundAgent = false, want true")
	}
	if e.EventName() != "sessionEnd" {
		t.Errorf("EventName = %q, want sessionEnd", e.EventName())
	}
}

func TestDecode_SessionEnd_optionalErrorMessage(t *testing.T) {
	e := hooktest.Decode[Event](t, Event{}.Target(), `{
		"hook_event_name":"sessionEnd",
		"conversation_id":"c1",
		"reason":"completed",
		"duration_ms":1200,
		"is_background_agent":false,
		"final_status":"ok"
	}`)

	if e.Reason != "completed" {
		t.Errorf("Reason = %q, want completed", e.Reason)
	}
	if e.IsBackgroundAgent {
		t.Error("IsBackgroundAgent = true, want false")
	}
}
