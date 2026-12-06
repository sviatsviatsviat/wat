package pretooluse

import (
	"bytes"
	"encoding/json"
	"maps"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

const copilotPreToolUse = `{
  "hook_event_name": "PreToolUse",
  "session_id": "s1",
  "timestamp": "2026-07-12T10:00:00Z",
  "cwd": "/w",
  "tool_name": "bash",
  "tool_input": {"command": "rm -rf /"}
}`

func TestDecodeEncode_PreToolDeny(t *testing.T) {
	ev, err := Target().Decode([]byte(copilotPreToolUse))
	if err != nil {
		t.Fatal(err)
	}
	pre, ok := ev.(Event)
	if !ok || pre.SessionID != "s1" || pre.Cwd != "/w" {
		t.Fatalf("bad event: %+v", ev)
	}
	if pre.NativeToolName() != "bash" || pre.ShellCommand() != "rm -rf /" {
		t.Fatalf("bad tool: name=%q shell=%q", pre.NativeToolName(), pre.ShellCommand())
	}

	out, code, err := Deny("destructive command").Encode()
	if err != nil || code != 0 {
		t.Fatalf("encode: %v code=%d", err, code)
	}
	var got struct {
		Decision string `json:"permission_decision"`
		Reason   string `json:"permission_decision_reason"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got.Decision != "deny" || got.Reason != "destructive command" {
		t.Fatalf("bad output: %s", out)
	}
}

func TestDecode_VSCodePreToolBash(t *testing.T) {
	raw := `{
  "hook_event_name": "PreToolUse",
  "session_id": "s1",
  "timestamp": "2026-07-12T10:00:00Z",
  "cwd": "/w",
  "tool_name": "Bash",
  "tool_input": {"command": "ls -la"}
}`
	ev, err := Target().Decode([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	pre, ok := ev.(Event)
	if !ok || pre.NativeToolName() != "Bash" || pre.ShellCommand() != "ls -la" {
		t.Fatalf("PreToolUse=%+v", ev)
	}
}

func TestDecode_PreToolUse_InvalidJSON(t *testing.T) {
	raw := []byte(`{"hook_event_name":"PreToolUse","session_id":"s1","cwd":"/w","tool_name":123}`)
	hooktest.AssertDecodeError(t, Target(), raw, runtime.ErrDecodePayload)
}

func TestDecode_ToolInputNotAliased(t *testing.T) {
	raw := []byte(`{"hook_event_name":"PreToolUse","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","tool_name":"bash","tool_input":{"command":"ls"}}`)
	ev, err := Target().Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	pre := ev.(Event)
	got := pre.ToolInput.Raw()
	got[0] = 'X'
	if bytes.Equal(pre.ToolInput.Raw(), got) {
		t.Fatal("ToolInput.Raw() did not return a defensive copy")
	}
}

func TestEncode_PreToolAllowModifiedArgs(t *testing.T) {
	out, code, err := Allow().WithModifiedArgs(map[string]any{"command": "echo safe"}).Encode()
	if err != nil || code != 0 {
		t.Fatal(err, code)
	}
	if !strings.Contains(string(out), `"permission_decision":"allow"`) || !strings.Contains(string(out), `"modified_args"`) {
		t.Fatalf("bad output: %s", out)
	}
}

func TestEncode_ZeroOutput(t *testing.T) {
	out := Noop()
	if !out.IsZero() {
		t.Fatal("noop should be zero")
	}
}

func TestMerge_PreTool_denyBeatsAllowAndStops(t *testing.T) {
	a := Allow()
	b := Deny("blocked")
	merged := hooktest.Merge(t, a, b)
	out := merged.(output)
	if out.Fields.decision != event.DecisionDeny || out.Fields.reason != "blocked" {
		t.Fatalf("got decision=%q reason=%q", out.Fields.decision, out.Fields.reason)
	}
	if !merged.Stop() {
		t.Fatal("deny should stop")
	}
}

func TestMerge_PreTool_equalRankReasonsJoin(t *testing.T) {
	hooktest.AssertEqualRankReasonsJoin(t, Ask, Deny, func(o common.Output) (string, string) {
		f := o.(output).Fields
		return string(f.decision), f.reason
	})
}

func TestMerge_PreTool_modifiedArgsOverwriteWarns(t *testing.T) {
	first := map[string]any{"cmd": "a"}
	second := map[string]any{"cmd": "b"}
	orig := maps.Clone(first)
	a := Allow().WithModifiedArgs(first)
	b := Allow().WithModifiedArgs(second)
	merged := hooktest.Merge(t, a, b, "modified_args: overwritten by later handler")
	out := merged.(output)
	if out.Fields.modifiedArgs["cmd"] != "b" {
		t.Fatalf("modifiedArgs = %v", out.Fields.modifiedArgs)
	}
	if !maps.Equal(first, orig) {
		t.Fatalf("caller map mutated")
	}
}

func TestToolInput_AsBash(t *testing.T) {
	ev, err := Target().Decode([]byte(`{"hook_event_name":"PreToolUse","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","tool_name":"Bash","tool_input":{"command":"ls -la"}}`))
	if err != nil {
		t.Fatal(err)
	}
	pre := ev.(Event)
	input, ok := pre.Input().AsBash()
	if !ok || input.Command != "ls -la" {
		t.Fatalf("AsBash = %+v, %v", input, ok)
	}
}

func TestDecode_PreToolUse_MissingToolName(t *testing.T) {
	_, err := Target().Decode([]byte(`{"hook_event_name":"PreToolUse","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","toolName":"bash","toolArgs":{"command":"pwd"}}`))
	if err == nil {
		t.Fatal("expected decode error for camelCase tool fields")
	}
	if !strings.Contains(err.Error(), "tool_name is required") {
		t.Fatalf("err = %v", err)
	}
}
