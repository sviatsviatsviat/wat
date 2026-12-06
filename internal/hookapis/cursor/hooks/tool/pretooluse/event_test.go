package pretooluse

import (
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

func TestEncode_Noop(t *testing.T) {
	hooktest.CheckNoopVariant(t, cursor.NoopPermission(), cursor.NoopPermission().WithUpdatedInput(map[string]any{"command": "git status"}), "updated input without a verdict", `{"updated_input":{"command":"git status"}}`)
}

func TestToolInput_AsShell(t *testing.T) {
	ev, err := Target().Decode([]byte(`{"hook_event_name":"preToolUse","conversation_id":"c1","tool_name":"Shell","tool_input":{"command":"ls"},"tool_use_id":"t1"}`))
	if err != nil {
		t.Fatal(err)
	}
	pre := ev.(Event)
	input, ok := pre.ToolInput.AsShell()
	if !ok || input.Command != "ls" {
		t.Fatalf("AsShell = %+v, %v", input, ok)
	}
}

func TestDecode_PreToolUse(t *testing.T) {
	e := hooktest.Decode[Event](t, Target(), `{"hook_event_name":"preToolUse","conversation_id":"c1","tool_name":"Shell","tool_input":{"command":"ls"},"tool_use_id":"t1","agent_message":"Installing dependencies..."}`)
	if e.ShellCommand() != "ls" {
		t.Fatalf("ShellCommand=%q", e.ShellCommand())
	}
	if e.AgentMessage != "Installing dependencies..." {
		t.Fatalf("AgentMessage=%q", e.AgentMessage)
	}
}

func TestEncode_PreToolUseAsk_schemaAcceptedNotEnforced(t *testing.T) {
	out := hooktest.Encode(t, cursor.AskPermission("confirm with user"), 0)
	got := string(out)
	if !strings.Contains(got, `"permission":"ask"`) {
		t.Fatalf("Ask must still encode schema-accepted ask: %s", got)
	}
	if !strings.Contains(got, `"agent_message":"confirm with user"`) {
		t.Fatalf("missing agent_message: %s", got)
	}
}

func TestDecode_PreToolUse_InvalidJSON(t *testing.T) {
	raw := []byte(`{"hook_event_name":"preToolUse","conversation_id":"c1","tool_name":123}`)
	hooktest.AssertDecodeError(t, Target(), raw, runtime.ErrDecodePayload)
}

func TestTargetDecode_missingToolNameIsAnError(t *testing.T) {
	ev, err := Target().Decode([]byte(`{"hook_event_name":"preToolUse","conversation_id":"c1"}`))
	if err == nil {
		t.Fatalf("Decode = %#v, want an error for a payload without tool_name", ev)
	}
	if !errors.Is(err, runtime.ErrDecodePayload) {
		t.Fatalf("err = %v, want ErrDecodePayload", err)
	}
}
