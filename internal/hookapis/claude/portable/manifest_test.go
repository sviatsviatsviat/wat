package portable_test

import (
	"testing"

	claudeportable "github.com/sviatsviatsviat/wat/internal/hookapis/claude/portable"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestManifest(t *testing.T) {
	hooktest.CheckAgentManifest(t, "claude", claudeportable.Manifest())
}

func TestPortableHooks(t *testing.T) {
	hooktest.CheckHooks(t, claudeportable.Manifest(),
		hooktest.HookCase{Hook: "pretool", Native: "PreToolUse", Payload: `{"hook_event_name":"PreToolUse","session_id":"s1","tool_name":"Bash","tool_input":{"command":"ls"},"tool_use_id":"t1"}`, Responses: map[string]hooktest.Response{"ask": {Stdout: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"sure?"}}`}}},
		hooktest.HookCase{Hook: "stop", Native: "Stop", Payload: `{"hook_event_name":"Stop","session_id":"s1","stop_hook_active":false,"last_assistant_message":"done"}`, Event: `{"Agent":"claude","Name":"Stop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":"done"},"Subagent":null}`, Responses: map[string]hooktest.Response{"follow up": {Stdout: `{"decision":"block","reason":"run the tests"}`}}},
		hooktest.HookCase{Hook: "subagentstop", Native: "SubagentStop", Payload: `{"hook_event_name":"SubagentStop","session_id":"s1","agent_id":"a1","agent_type":"Explore","last_assistant_message":"done"}`, Event: `{"Agent":"claude","Name":"SubagentStop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":"done"},"Subagent":{"ID":"a1","Type":"Explore","Task":"","Summary":"done","Status":"","TranscriptPath":"","LoopCount":0}}`, Responses: map[string]hooktest.Response{"follow up": {Stdout: `{"decision":"block","reason":"run the tests"}`}}},
	)
}
