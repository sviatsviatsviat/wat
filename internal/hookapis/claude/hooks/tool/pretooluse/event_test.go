package pretooluse

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestEncode_PreToolAsk(t *testing.T) {
	hooktest.AssertEncoded(t, Ask("sure?"), `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"sure?"}}`, 0)
	hooktest.AssertEncoded(t, Ask(""), `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask"}}`, 0)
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
	hooktest.AssertDecodeError(t, Event{}.Target(), raw)
}

func TestMerge_PreToolUse_reasonsJoin(t *testing.T) {
	hooktest.AssertFollowUpsJoin(t, Ask, "permissionDecisionReason")
}

func TestTargetDecode_missingToolNameIsAnError(t *testing.T) {
	hooktest.AssertDecodeError(t, Event{}.Target(), []byte(`{"hook_event_name":"PreToolUse","session_id":"s1"}`))
}

func TestResultHook_PreToolUse(t *testing.T) {
	hooktest.AssertResultHook[Event, *Output](t, Event{}.Target(), `{"hook_event_name":"PreToolUse","session_id":"s1","tool_name":"Bash","tool_input":{"command":"ls"}}`, Ask("no"))
}
