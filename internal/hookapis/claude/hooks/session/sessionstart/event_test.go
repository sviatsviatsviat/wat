package sessionstart

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestEncode_Env(t *testing.T) {
	envPath := filepath.Join(t.TempDir(), "env.sh")
	t.Setenv("CLAUDE_ENV_FILE", envPath)
	out := hooktest.Encode(t, Noop().WithEnv(map[string]string{"FOO": "bar", "BAZ": "qux"}), event.SuccessExit)
	if out != nil {
		t.Fatalf("env-only result should produce no stdout, got %q", out)
	}
	written, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	got := string(written)
	for _, line := range []string{`export FOO='bar'`, `export BAZ='qux'`} {
		if !strings.Contains(got, line) {
			t.Fatalf("env file = %q, want lines containing %s", got, line)
		}
	}
}

func TestDecode(t *testing.T) {
	ev := hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"SessionStart","source":"startup","model":"claude-3"}`)
	if ev.Source != "startup" || ev.Model != "claude-3" {
		t.Fatalf("session start fields = %+v", ev)
	}
}

func TestMerge_contextJoins(t *testing.T) {
	merged := hooktest.Merge(t, Context("one"), Context("two"))
	hooktest.AssertEncoded(t, merged, `{"hookSpecificOutput":{"additionalContext":"one\n\ntwo","hookEventName":"SessionStart"}}`, 0)
	hooktest.AssertStops(t, merged, false)
}
