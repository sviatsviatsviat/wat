package pretooluse

import (
	"errors"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
)

func TestEncode_PreToolAsk(t *testing.T) {
	hooktest.AssertEncoded(t, Ask("sure?"), `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"sure?"}}`, event.SuccessExit)
	hooktest.AssertEncoded(t, Ask(""), `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask"}}`, event.SuccessExit)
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

func TestMerge_PreToolUse_reasonsJoin(t *testing.T) {
	hooktest.AssertFollowUpsJoin(t, Ask, "permissionDecisionReason")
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
