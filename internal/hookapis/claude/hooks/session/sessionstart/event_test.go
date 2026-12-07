package sessionstart

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode(t *testing.T) {
	ev := hooktest.Decode[Event](t, Event{}.Target(), `{"session_id":"s","hook_event_name":"SessionStart","source":"startup","model":"claude-3"}`)
	if ev.Source != "startup" || ev.Model != "claude-3" {
		t.Fatalf("session start fields = %+v", ev)
	}
}

func TestMerge_contextJoins(t *testing.T) {
	merged := hooktest.Merge(t, Context("one"), Context("two"))
	hooktest.AssertEncoded(t, merged, `{"hookSpecificOutput":{"additionalContext":"one\n\ntwo","hookEventName":"SessionStart"}}`, 0)
	hooktest.AssertStops(t, merged, false)
}
