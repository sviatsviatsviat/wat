package stopfailure

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_Failure(t *testing.T) {
	ev := hooktest.Decode[Event](t, Target(), `{
		"session_id":"s",
		"hook_event_name":"StopFailure",
		"error":"rate_limit",
		"error_details":"429 Too Many Requests",
		"last_assistant_message":"API Error: Rate limit reached"
	}`)
	if ev.Error != "rate_limit" {
		t.Fatalf("Error = %q", ev.Error)
	}
	if ev.ErrorDetails != "429 Too Many Requests" {
		t.Fatalf("ErrorDetails = %q", ev.ErrorDetails)
	}
	if ev.LastAssistantMessage != "API Error: Rate limit reached" {
		t.Fatalf("LastAssistantMessage = %q", ev.LastAssistantMessage)
	}
}
