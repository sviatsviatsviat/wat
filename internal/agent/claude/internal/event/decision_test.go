package event

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecisionOutput_Block(t *testing.T) {
	out := hooktest.Encode(t, BlockDecision[struct{}]("UserPromptExpansion", "no deploy"), SuccessExit)
	got := hooktest.Object(t, out)
	if got["decision"] != "block" || got["reason"] != "no deploy" {
		t.Fatalf("got %s", out)
	}
	if _, ok := got["hookSpecificOutput"]; ok {
		t.Fatalf("unexpected hookSpecificOutput: %s", out)
	}
}

func TestDecisionOutput_Context(t *testing.T) {
	out := hooktest.Encode(t, ContextDecision[struct{}]("PreCompact", "keep tests"), SuccessExit)
	got := hooktest.Object(t, out)
	hso := hooktest.FieldObject(t, got, "hookSpecificOutput")
	if hso["hookEventName"] != "PreCompact" || hso["additionalContext"] != "keep tests" {
		t.Fatalf("got %s", out)
	}
}

func TestDecisionOutput_MergeBlockWins(t *testing.T) {
	a := ContextDecision[struct{}]("ConfigChange", "note")
	b := BlockDecision[struct{}]("ConfigChange", "blocked")
	merged, _, err := a.Merge(b)
	if err != nil {
		t.Fatal(err)
	}
	out := hooktest.Encode(t, merged, SuccessExit)
	if !strings.Contains(string(out), `"decision":"block"`) {
		t.Fatalf("got %s", out)
	}
	if !merged.Stop() {
		t.Fatal("expected Stop after block")
	}
}

func TestExitBlockOutput_Block(t *testing.T) {
	block := BlockExitBlock("TeammateIdle", "keep working").(exitBlockOutput)
	out := hooktest.Encode(t, block, BlockExit)
	if string(out) != "keep working" {
		t.Fatalf("stdout body = %q", out)
	}
	if !block.BodyOnStderr() {
		t.Fatal("BlockExit body should report BodyOnStderr")
	}
}

func TestExitBlockOutput_Context(t *testing.T) {
	ctxOut := ContextExitBlock("TaskCreated", "logged").(exitBlockOutput)
	out := hooktest.Encode(t, ctxOut, SuccessExit)
	if ctxOut.BodyOnStderr() {
		t.Fatal("JSON context must not report BodyOnStderr")
	}
	got := hooktest.Object(t, out)
	hso := got["hookSpecificOutput"].(map[string]any)
	if hso["additionalContext"] != "logged" {
		t.Fatalf("got %s", out)
	}
}

func TestExitBlockOutput_MergeBlockClearsJSON(t *testing.T) {
	a := ContextExitBlock("TaskCompleted", "ctx")
	b := BlockExitBlock("TaskCompleted", "not done")
	merged, _, err := a.Merge(b)
	if err != nil {
		t.Fatal(err)
	}
	out := hooktest.Encode(t, merged, BlockExit)
	if string(out) != "not done" {
		t.Fatalf("body = %q", out)
	}
}
