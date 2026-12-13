package beforeshellexecution

import "testing"

func TestDecode(t *testing.T) {
	target := Event{}.Target()
	if target.Agent != "cursor" || target.Event != "beforeShellExecution" {
		t.Fatalf("Target = %s/%s, want cursor/beforeShellExecution", target.Agent, target.Event)
	}
	decoded, err := target.Decode([]byte(`{"hook_event_name":"beforeShellExecution","conversation_id":"c1","command":"git push --force","cwd":"/w"}`))
	if err != nil {
		t.Fatal(err)
	}
	ev, ok := decoded.(Event)
	if !ok || ev.ConversationID != "c1" || ev.Cwd != "/w" || ev.Command != "git push --force" {
		t.Fatalf("Decode = %#v", decoded)
	}
}
