package beforereadfile

import "testing"

func TestDecode(t *testing.T) {
	target := Event{}.Target()
	if target.Agent != "cursor" || target.Event != "beforeReadFile" {
		t.Fatalf("Target = %s/%s, want cursor/beforeReadFile", target.Agent, target.Event)
	}
	decoded, err := target.Decode([]byte(`{"hook_event_name":"beforeReadFile","conversation_id":"c1","file_path":"a.go","content":"package main"}`))
	if err != nil {
		t.Fatal(err)
	}
	if ev, ok := decoded.(Event); !ok || ev.ConversationID != "c1" {
		t.Fatalf("Decode = %#v", decoded)
	}
}
