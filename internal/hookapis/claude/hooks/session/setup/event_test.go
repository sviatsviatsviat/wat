package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestDecode(t *testing.T) {
	e := hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"Setup","trigger":"init"}`)
	if e.Trigger != "init" {
		t.Fatalf("Trigger = %q, want init", e.Trigger)
	}
}

func TestEncode_Context(t *testing.T) {
	got := hooktest.EncodedObject(t, Context("deps installed"), event.SuccessExit)
	hso := hooktest.FieldObject(t, got, "hookSpecificOutput")
	if hso["hookEventName"] != hookEventName || hso["additionalContext"] != "deps installed" {
		t.Fatalf("hso = %v", hso)
	}
}

func TestEncode_Env(t *testing.T) {
	envPath := filepath.Join(t.TempDir(), "env.sh")
	t.Setenv("CLAUDE_ENV_FILE", envPath)
	out := hooktest.Encode(t, Noop().WithEnv(map[string]string{"FOO": "bar"}), event.SuccessExit)
	if out != nil {
		t.Fatalf("env-only result should produce no stdout, got %q", out)
	}
	written, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(written), `export FOO='bar'`) {
		t.Fatalf("env file = %q", written)
	}
}
