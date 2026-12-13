package stopevent

import "testing"

func TestDecode(t *testing.T) {
	target := Event{}.Target()
	if target.Agent != "cursor" || target.Event != "stop" {
		t.Fatalf("Target = %s/%s, want cursor/stop", target.Agent, target.Event)
	}
	decoded, err := target.Decode([]byte(`{"hook_event_name":"stop","conversation_id":"c1","status":"error","loop_count":1}`))
	if err != nil {
		t.Fatal(err)
	}
	ev, ok := decoded.(Event)
	if !ok || ev.ConversationID != "c1" || ev.Status != "error" || ev.LoopCount != 1 {
		t.Fatalf("Decode = %#v", decoded)
	}
}
