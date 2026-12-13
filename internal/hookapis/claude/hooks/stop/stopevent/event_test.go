package stopevent

import "testing"

func TestDecode(t *testing.T) {
	target := Event{}.Target()
	if target.Agent != "claude" || target.Event != "Stop" {
		t.Fatalf("Target = %s/%s, want claude/Stop", target.Agent, target.Event)
	}
	for _, active := range []bool{false, true} {
		raw := `{"session_id":"s1","hook_event_name":"Stop","last_assistant_message":"bye","stop_hook_active":false}`
		if active {
			raw = `{"session_id":"s1","hook_event_name":"Stop","last_assistant_message":"bye","stop_hook_active":true}`
		}
		decoded, err := target.Decode([]byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		ev, ok := decoded.(Event)
		if !ok || ev.SessionID != "s1" || ev.LastAssistantMessage != "bye" || ev.StopHookActive != active {
			t.Fatalf("Decode(%s) = %#v", raw, decoded)
		}
	}
}
