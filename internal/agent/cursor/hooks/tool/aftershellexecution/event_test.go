package aftershellexecution

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_AfterShellExecution(t *testing.T) {
	e := hooktest.Decode[Event](t, Target(), `{
  "hook_event_name":"afterShellExecution",
  "conversation_id":"c1",
  "command":"ls",
  "output":"a\nb",
  "duration":10,
  "sandbox":true
}`)
	if e.Command != "ls" || e.Output != "a\nb" || e.Duration != 10 || !e.Sandbox {
		t.Fatalf("event=%+v", e)
	}
	if got := e.DurationMillis(); got != 10 {
		t.Fatalf("DurationMillis() = %d, want 10", got)
	}
}

func TestDecode_AfterShellExecution_durationMs(t *testing.T) {
	e := hooktest.Decode[Event](t, Target(), `{
  "hook_event_name":"afterShellExecution",
  "conversation_id":"c1",
  "command":"echo hi",
  "output":"hi",
  "duration_ms":25,
  "sandbox":false
}`)
	if e.Sandbox {
		t.Fatalf("Sandbox = true, want false")
	}
	if got := e.DurationMillis(); got != 25 {
		t.Fatalf("DurationMillis() = %d, want 25", got)
	}
}
