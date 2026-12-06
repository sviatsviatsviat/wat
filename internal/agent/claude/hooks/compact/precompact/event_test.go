package precompact

import (
	"encoding/json"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

func TestDecode_PreCompact(t *testing.T) {
	mustDecode[Event](t, `{"session_id":"s","hook_event_name":"PreCompact","trigger":"manual","custom_instructions":"keep tests"}`, hookEventName)
}

func TestEncode_PreCompactBlock(t *testing.T) {
	out, code, err := Block("do not compact").Encode()
	if err != nil {
		t.Fatal(err)
	}
	if code != event.SuccessExit {
		t.Fatalf("exit = %d, want %d", code, event.SuccessExit)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got["decision"] != "block" || got["reason"] != "do not compact" {
		t.Fatalf("got %s", out)
	}
}

func TestEncode_Context(t *testing.T) {
	out := Context("more guidance")
	body, code, err := out.Encode()
	const want = `{"hookSpecificOutput":{"additionalContext":"more guidance","hookEventName":"PreCompact"}}`
	if err != nil || code != event.SuccessExit || string(body) != want {
		t.Fatalf("Encode() = (%q, %d, %v), want (%q, %d, nil)", body, code, err, want, event.SuccessExit)
	}
	if out.Stop() {
		t.Fatal("context should allow later hooks to run")
	}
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
