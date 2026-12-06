package taskcreated

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestEncode_TaskCreatedBlock(t *testing.T) {
	out := hooktest.Encode(t, claude.BlockExit(Target(), "rollback task"), event.BlockExit)
	if string(out) != "rollback task" {
		t.Fatalf("body = %q", out)
	}
}

func TestEncode_Context(t *testing.T) {
	out := claude.ContextExitBlock(Target(), "more guidance")
	const want = `{"hookSpecificOutput":{"additionalContext":"more guidance","hookEventName":"TaskCreated"}}`
	hooktest.AssertEncoded(t, out, want, event.SuccessExit)
	if out.Stop() {
		t.Fatal("context should allow later hooks to run")
	}
}
