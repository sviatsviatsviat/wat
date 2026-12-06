package worktreeremove

import (
	"testing"
)

func TestDecode_WorktreeRemove(t *testing.T) {
	mustDecode[Event](t, `{"session_id":"s","hook_event_name":"WorktreeRemove","worktree_path":"/wt"}`, hookEventName)
}

func mustDecode[E any](t *testing.T, raw, wantName string) E {
	t.Helper()
	ev, err := Target().Decode([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if ev.EventName() != wantName {
		t.Fatalf("EventName() = %q, want %q", ev.EventName(), wantName)
	}
	typed, ok := ev.(E)
	if !ok {
		t.Fatalf("want %T, got %T", *new(E), ev)
	}
	return typed
}
