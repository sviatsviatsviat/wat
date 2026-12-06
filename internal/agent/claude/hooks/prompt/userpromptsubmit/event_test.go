package userpromptsubmit

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

func TestEncode_UserPromptBlock(t *testing.T) {
	out, code, err := Block("blocked prompt").Encode()
	if err != nil {
		t.Fatal(err)
	}
	if code != event.SuccessExit {
		t.Fatalf("exit = %d, want %d", code, event.SuccessExit)
	}
	if !strings.Contains(string(out), `"decision":"block"`) || !strings.Contains(string(out), "blocked prompt") {
		t.Fatalf("bad output: %s", out)
	}
}

func TestDecode_UserPromptSubmit(t *testing.T) {
	mustDecode[Event](t, `{"session_id":"s","hook_event_name":"UserPromptSubmit","prompt":"hello"}`, hookEventName)
}

func TestEncode_Context(t *testing.T) {
	out := Context("more guidance")
	body, code, err := out.Encode()
	const want = `{"hookSpecificOutput":{"additionalContext":"more guidance","hookEventName":"UserPromptSubmit"}}`
	if err != nil || code != event.SuccessExit || string(body) != want {
		t.Fatalf("Encode() = (%q, %d, %v), want (%q, %d, nil)", body, code, err, want, event.SuccessExit)
	}
	if out.Stop() {
		t.Fatal("context should allow later hooks to run")
	}
}

func TestEncode_Noop(t *testing.T) {
	tests := []struct {
		name string
		out  Output
		want string
	}{
		{name: "empty", out: Noop()},
		{
			name: "session title only",
			out:  Noop().WithSessionTitle("review"),
			want: `{"hookSpecificOutput":{"hookEventName":"UserPromptSubmit","sessionTitle":"review"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, code, err := tt.out.Encode()
			if err != nil || code != 0 || string(body) != tt.want {
				t.Fatalf("Encode() = (%q, %d, %v), want (%q, 0, nil)", body, code, err, tt.want)
			}
			if tt.out.IsZero() != (tt.want == "") || tt.out.Stop() {
				t.Fatalf("IsZero() = %v, Stop() = %v", tt.out.IsZero(), tt.out.Stop())
			}
		})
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
