package posttoolbatch

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

func TestDecode_PostToolBatch(t *testing.T) {
	mustDecode[Event](t, `{"session_id":"s","hook_event_name":"PostToolBatch"}`, event.PostToolBatch)
}

func TestEncode_PostToolBatchContext(t *testing.T) {
	out, code, err := Context("batch note").Encode()
	if err != nil {
		t.Fatal(err)
	}
	if code != event.SuccessExit {
		t.Fatalf("exit = %d", code)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	hso, ok := got["hookSpecificOutput"].(map[string]any)
	if !ok || hso["additionalContext"] != "batch note" {
		t.Fatalf("got %s", out)
	}
}

func TestEncode_PostToolBatchBlock(t *testing.T) {
	out, code, err := Block("stop loop").Encode()
	if err != nil {
		t.Fatal(err)
	}
	if code != event.SuccessExit {
		t.Fatalf("exit = %d, want %d", code, event.SuccessExit)
	}
	if !strings.Contains(string(out), `"decision":"block"`) || !strings.Contains(string(out), "stop loop") {
		t.Fatalf("got %s", out)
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
