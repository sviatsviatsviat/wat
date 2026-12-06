package pretooluse

import (
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
)

func TestEncode_Noop(t *testing.T) {
	tests := []struct {
		name string
		out  Output
		want string
	}{
		{name: "empty", out: Noop()},
		{
			name: "updated input without a verdict",
			out:  Noop().WithUpdatedInput(map[string]any{"command": "git status"}),
			want: `{"updated_input":{"command":"git status"}}`,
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

func mustDecode[E any](t *testing.T, raw string) E {
	t.Helper()
	ev, err := Target().Decode([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if ev.EventName() == "" {
		t.Fatal("EventName empty")
	}
	typed, ok := ev.(E)
	if !ok {
		t.Fatalf("want %T, got %T", *new(E), ev)
	}
	return typed
}

func TestToolInput_AsShell(t *testing.T) {
	ev, err := Target().Decode([]byte(`{"hook_event_name":"preToolUse","conversation_id":"c1","tool_name":"Shell","tool_input":{"command":"ls"},"tool_use_id":"t1"}`))
	if err != nil {
		t.Fatal(err)
	}
	pre := ev.(Event)
	input, ok := pre.ToolInput.AsShell()
	if !ok || input.Command != "ls" {
		t.Fatalf("AsShell = %+v, %v", input, ok)
	}
}

func TestDecode_PreToolUse(t *testing.T) {
	e := mustDecode[Event](t, `{"hook_event_name":"preToolUse","conversation_id":"c1","tool_name":"Shell","tool_input":{"command":"ls"},"tool_use_id":"t1","agent_message":"Installing dependencies..."}`)
	if e.ShellCommand() != "ls" {
		t.Fatalf("ShellCommand=%q", e.ShellCommand())
	}
	if e.AgentMessage != "Installing dependencies..." {
		t.Fatalf("AgentMessage=%q", e.AgentMessage)
	}
}

func TestEncode_PreToolUseAsk_schemaAcceptedNotEnforced(t *testing.T) {
	out, code, err := Ask("confirm with user").Encode()
	if err != nil {
		t.Fatal(err)
	}
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	got := string(out)
	if !strings.Contains(got, `"permission":"ask"`) {
		t.Fatalf("Ask must still encode schema-accepted ask: %s", got)
	}
	if !strings.Contains(got, `"agent_message":"confirm with user"`) {
		t.Fatalf("missing agent_message: %s", got)
	}
}

func TestDecode_PreToolUse_InvalidJSON(t *testing.T) {
	raw := []byte(`{"hook_event_name":"preToolUse","conversation_id":"c1","tool_name":123}`)
	_, err := Target().Decode(raw)
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, runtime.ErrDecodePayload) {
		t.Fatalf("errors.Is ErrDecodePayload = false, err = %v", err)
	}
}

func TestTargetDecode_missingToolNameIsAnError(t *testing.T) {
	ev, err := Target().Decode([]byte(`{"hook_event_name":"preToolUse","conversation_id":"c1"}`))
	if err == nil {
		t.Fatalf("Decode = %#v, want an error for a payload without tool_name", ev)
	}
	if !errors.Is(err, runtime.ErrDecodePayload) {
		t.Fatalf("err = %v, want ErrDecodePayload", err)
	}
}
