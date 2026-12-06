package pretooluse

import (
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookkit"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
)

var testCodec = hookkit.NewCodec(runtime.Dialect, runtime.ErrEmptyPayload, runtime.ErrDecodePayload, runtime.ErrEventNameRequired)

func TestEncode_PreToolDeny(t *testing.T) {
	out, code, err := results{}.Deny("destructive command").Encode()
	if err != nil {
		t.Fatal(err)
	}
	if code != event.SuccessExit {
		t.Fatalf("exit = %d", code)
	}
	if !strings.Contains(string(out), `"permissionDecision":"deny"`) {
		t.Fatalf("bad output: %s", out)
	}
}

func TestEncode_ZeroOutput(t *testing.T) {
	out := results{}.Noop()
	if !out.IsZero() {
		t.Fatal("noop should be zero")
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
	ev, err := testCodec.Decode([]byte(preToolUsePayload))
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
	_, err := testCodec.Decode(raw)
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, runtime.ErrDecodePayload) {
		t.Fatalf("errors.Is ErrDecodePayload = false, err = %v", err)
	}
}

func TestMerge_PreToolUse_denyBeatsAllowAndStops(t *testing.T) {
	a := results{}.Allow().WithAdditionalContext("ctx-a")
	b := results{}.Deny("nope").WithAdditionalContext("ctx-b")
	merged, warnings, err := a.Merge(b.(hookkit.Output))
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	out := merged.(output)
	if out.decision != event.DecisionDeny || out.reason != "nope" {
		t.Fatalf("decision = %q reason = %q", out.decision, out.reason)
	}
	if out.additionalContext != "ctx-a\n\nctx-b" {
		t.Fatalf("context = %q", out.additionalContext)
	}
	if !merged.Stop() {
		t.Fatal("deny should stop")
	}
}

func TestMerge_PreToolUse_deferBeatsAskAndAllow(t *testing.T) {
	merged, _, err := results{}.Ask("confirm").Merge(results{}.Defer().(hookkit.Output))
	if err != nil {
		t.Fatal(err)
	}
	out := merged.(output)
	if out.decision != event.DecisionDefer {
		t.Fatalf("decision = %q, want defer", out.decision)
	}
	if merged.Stop() {
		t.Fatal("defer should not stop")
	}

	merged, _, err = results{}.Defer().Merge(results{}.Allow().(hookkit.Output))
	if err != nil {
		t.Fatal(err)
	}
	if merged.(output).decision != event.DecisionDefer {
		t.Fatalf("decision = %q, want defer over allow", merged.(output).decision)
	}
}

func TestMerge_PreToolUse_denyBeatsDefer(t *testing.T) {
	merged, _, err := results{}.Defer().Merge(results{}.Deny("nope").(hookkit.Output))
	if err != nil {
		t.Fatal(err)
	}
	out := merged.(output)
	if out.decision != event.DecisionDeny || out.reason != "nope" {
		t.Fatalf("decision = %q reason = %q", out.decision, out.reason)
	}
	if !merged.Stop() {
		t.Fatal("deny should stop")
	}
}

func TestEncode_PreToolDefer(t *testing.T) {
	body, code, err := results{}.Defer().Encode()
	if err != nil {
		t.Fatal(err)
	}
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.Contains(string(body), `"permissionDecision":"defer"`) {
		t.Fatalf("body = %s", body)
	}
}

func TestMerge_PreToolUse_updatedInputOverwriteWarns(t *testing.T) {
	first := map[string]any{"command": "echo a"}
	second := map[string]any{"command": "echo b"}
	origFirst := maps.Clone(first)
	a := results{}.Allow().WithUpdatedInput(first)
	b := results{}.Allow().WithUpdatedInput(second)
	merged, warnings, err := a.Merge(b.(hookkit.Output))
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 1 || warnings[0] != "updatedInput: overwritten by later handler" {
		t.Fatalf("warnings = %v", warnings)
	}
	out := merged.(output)
	if out.updatedInput["command"] != "echo b" {
		t.Fatalf("updatedInput = %v", out.updatedInput)
	}
	if !maps.Equal(first, origFirst) {
		t.Fatalf("caller map mutated: %v", first)
	}
}

func TestMerge_PreToolUse_askDoesNotStop(t *testing.T) {
	out := results{}.Ask("confirm")
	if out.(output).Stop() {
		t.Fatal("ask should not stop")
	}
}

func init() {
	register(testCodec)
}

func TestTargetDecode_missingToolNameIsAnError(t *testing.T) {
	ev, err := Target().Decode([]byte(`{"hook_event_name":"PreToolUse","session_id":"s1"}`))
	if err == nil {
		t.Fatalf("Decode = %#v, want an error for a payload without tool_name", ev)
	}
	if !errors.Is(err, runtime.ErrDecodePayload) {
		t.Fatalf("err = %v, want ErrDecodePayload", err)
	}
}
