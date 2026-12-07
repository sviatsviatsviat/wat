package subagentstart

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_SubagentStart(t *testing.T) {
	hooktest.Decode[Event](t, Event{}.Target(), `{"session_id":"s","hook_event_name":"SubagentStart","agent_id":"a1","agent_type":"reviewer"}`)
}
