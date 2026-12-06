package messagedisplay

import (
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func TestDecode_MessageDisplay(t *testing.T) {
	hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"MessageDisplay","turn_id":"1","message_id":"m1","index":0,"final":true,"delta":"hi"}`)
}

func TestEncode_MessageDisplayOverride(t *testing.T) {
	out := Override("")
	if out.IsZero() || out.Stop() {
		t.Fatal("an empty override should clear the displayed text and allow later hooks to run")
	}
	const want = `{"hookSpecificOutput":{"displayContent":"","hookEventName":"MessageDisplay"}}`
	hooktest.AssertEncoded(t, out, want, event.SuccessExit)
}

func TestMerge_MessageDisplayOverride(t *testing.T) {
	first := Override("original").WithSystemMessage("update")
	later := Override("replacement").
		WithContinue(false).
		WithStopReason("finished").
		WithSuppressOutput(true).
		WithTerminalSequence("\x1b]0;wat\a")
	merged, warnings, err := first.Merge(later)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{common.OverwriteWarning("displayContent")}; !slices.Equal(warnings, want) {
		t.Fatalf("warnings = %v, want %v", warnings, want)
	}
	body, code, err := merged.Encode()
	const want = `{"continue":false,"hookSpecificOutput":{"displayContent":"replacement","hookEventName":"MessageDisplay"},` +
		`"stopReason":"finished","suppressOutput":true,"systemMessage":"update","terminalSequence":"\u001b]0;wat\u0007"}`
	if err != nil || code != event.SuccessExit || string(body) != want {
		t.Fatalf("Encode() = (%q, %d, %v), want (%q, %d, nil)", body, code, err, want, event.SuccessExit)
	}
	if !merged.Stop() {
		t.Fatal("continue:false should stop later hooks")
	}
}
