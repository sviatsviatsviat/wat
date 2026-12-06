package event

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestMarshalHookOutput(t *testing.T) {
	t.Run("empty event name", func(t *testing.T) {
		out, code, err := MarshalHookOutput("", func(top, hso map[string]any) {})
		if err == nil {
			t.Fatal("expected error")
		}
		if !strings.Contains(err.Error(), "empty event name") {
			t.Fatalf("error = %v", err)
		}
		if code != SuccessExit {
			t.Fatalf("exit = %d, want %d", code, SuccessExit)
		}
		if out != nil {
			t.Fatalf("out = %q, want nil", out)
		}
	})

	t.Run("empty outputs", func(t *testing.T) {
		out, code, err := MarshalHookOutput("Notification", func(top, hso map[string]any) {})
		if err != nil {
			t.Fatal(err)
		}
		if code != SuccessExit {
			t.Fatalf("exit = %d, want %d", code, SuccessExit)
		}
		if out != nil {
			t.Fatalf("out = %q, want nil", out)
		}
	})

	t.Run("top-level only", func(t *testing.T) {
		out := marshalOK(t, func(top, hso map[string]any) {
			top["continue"] = false
			top["systemMessage"] = "stop"
		})
		got := hooktest.Object(t, out)
		if _, ok := got["hookSpecificOutput"]; ok {
			t.Fatalf("unexpected hookSpecificOutput: %s", out)
		}
		if got["continue"] != false || got["systemMessage"] != "stop" {
			t.Fatalf("top-level fields = %s", out)
		}
	})

	t.Run("hook-specific output", func(t *testing.T) {
		out := marshalOK(t, func(top, hso map[string]any) {
			hso["additionalContext"] = "note"
		})
		got := hooktest.Object(t, out)
		hso := hooktest.FieldObject(t, got, "hookSpecificOutput")
		if hso["hookEventName"] != "Notification" {
			t.Fatalf("hookEventName = %v, want %q", hso["hookEventName"], "Notification")
		}
		if hso["additionalContext"] != "note" {
			t.Fatalf("additionalContext = %v", hso["additionalContext"])
		}
	})
}

// marshalOK marshals a Notification output and fails the test unless it
// succeeds with SuccessExit.
func marshalOK(t *testing.T, fill func(top, hso map[string]any)) []byte {
	t.Helper()
	out, code, err := MarshalHookOutput("Notification", fill)
	if err != nil {
		t.Fatal(err)
	}
	if code != SuccessExit {
		t.Fatalf("exit = %d, want %d", code, SuccessExit)
	}
	return out
}
