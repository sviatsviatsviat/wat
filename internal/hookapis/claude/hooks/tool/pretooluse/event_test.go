package pretooluse

import (
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
)

func TestEncode_PreToolDeny(t *testing.T) {
	out := hooktest.Encode(t, Deny("destructive command"), event.SuccessExit)
	if !strings.Contains(string(out), `"permissionDecision":"deny"`) {
		t.Fatalf("bad output: %s", out)
	}
}

const preToolUsePayload = `{
  "session_id": "abc123",
  "transcript_path": "/tmp/t.jsonl",
  "cwd": "/home/user/proj",
  "permission_mode": "default",
  "hook_event_name": "PreToolUse",
  "tool_name": "Bash",
  "tool_use_id": "tu_1",
  "tool_input": {"command": "rm -rf /tmp/build", "description": "clean"}
}`

func TestDecode_PreToolUse(t *testing.T) {
	ev, err := Event{}.Target().Decode([]byte(preToolUsePayload))
	if err != nil {
		t.Fatal(err)
	}
	pre, ok := ev.(Event)
	if !ok || pre.ToolName != "Bash" || pre.SessionID != "abc123" {
		t.Fatalf("bad event: %+v", ev)
	}
}

func TestDecode_PreToolUse_InvalidJSON(t *testing.T) {
	raw := []byte(`{"session_id":"s1","hook_event_name":"PreToolUse","cwd":"/w","tool_name":123}`)
	hooktest.AssertDecodeError(t, Event{}.Target(), raw, runtime.ErrDecodePayload)
}

func TestMerge_PreToolUse_updatedInputOverwriteWarns(t *testing.T) {
	first := map[string]any{"command": "echo a"}
	second := map[string]any{"command": "echo b"}
	origFirst := maps.Clone(first)
	a := Allow().WithUpdatedInput(first)
	b := Allow().WithUpdatedInput(second)
	merged := hooktest.Merge(t, a, b, "updatedInput: overwritten by later handler")
	out := merged.(output)
	if out.Fields.updatedInput["command"] != "echo b" {
		t.Fatalf("updatedInput = %v", out.Fields.updatedInput)
	}
	if !maps.Equal(first, origFirst) {
		t.Fatalf("caller map mutated: %v", first)
	}
}

func TestMerge_PreToolUse_equalRankReasonsJoin(t *testing.T) {
	decide := func(o common.Output) (string, string) {
		return string(o.(output).Fields.decision), o.(output).Fields.reason
	}
	hooktest.AssertEqualRankReasonsJoin(t, Ask, Deny, decide)
}

func TestMerge_PreToolUse_askDoesNotStop(t *testing.T) {
	out := Ask("confirm")
	if out.(output).Stop() {
		t.Fatal("ask should not stop")
	}
}

func TestTargetDecode_missingToolNameIsAnError(t *testing.T) {
	ev, err := Event{}.Target().Decode([]byte(`{"hook_event_name":"PreToolUse","session_id":"s1"}`))
	if err == nil {
		t.Fatalf("Decode = %#v, want an error for a payload without tool_name", ev)
	}
	if !errors.Is(err, runtime.ErrDecodePayload) {
		t.Fatalf("err = %v, want ErrDecodePayload", err)
	}
}

func TestMerge_PreToolUse_denyBeatsAllowAndStops(t *testing.T) {
	merged := hooktest.Merge(t, Allow(), Deny("nope"))
	out := merged.(output)
	if out.Fields.decision != event.DecisionDeny || out.Fields.reason != "nope" {
		t.Fatalf("decision = %q reason = %q", out.Fields.decision, out.Fields.reason)
	}
	if !merged.Stop() {
		t.Fatal("deny should stop")
	}
}
