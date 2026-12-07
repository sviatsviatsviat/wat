package userpromptsubmit

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_UserPromptSubmit(t *testing.T) {
	hooktest.Decode[Event](t, Event{}.Target(), `{"session_id":"s","hook_event_name":"UserPromptSubmit","prompt":"hello"}`)
}
