package taskcompleted

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestEncode_TaskCompletedBlock(t *testing.T) {
	out := hooktest.Encode(t, claude.BlockExit(Target(), "not done"), event.BlockExit)
	if string(out) != "not done" {
		t.Fatalf("body = %q", out)
	}
}

func TestEncode_Context(t *testing.T) {
	out := claude.ContextExitBlock(Target(), "more guidance")
	const want = `{"hookSpecificOutput":{"additionalContext":"more guidance","hookEventName":"TaskCompleted"}}`
	hooktest.AssertEncoded(t, out, want, event.SuccessExit)
	if out.Stop() {
		t.Fatal("context should allow later hooks to run")
	}
}
