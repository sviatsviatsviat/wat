package portable_test

import (
	"encoding/json"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/pretooluse"
	copilotportable "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	blockRunTestsOutput = `{"decision":"block","reason":"run the tests"}`
)

const (
	contextHook    = "context"
	followUpPrompt = "follow up"
)

const (
	editOldNewPayload   = `{"hook_event_name":"PreToolUse","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"edit","tool_input":{"path":"a.go","old_str":"x","new_str":"y"}}`
	editFileTextPayload = `{"hook_event_name":"PreToolUse","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"str_replace_editor","tool_input":{"file_path":"a.go","file_text":"package a"}}`
)

func TestPortableHooks(t *testing.T) {
	hooktest.CheckHooks(t, copilotportable.Manifest(),
		hooktest.HookCase{Hook: "pretool", Native: "PreToolUse", Payload: `{"hook_event_name":"PreToolUse","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"bash","tool_input":{"command":"ls"}}`, Responses: map[string]hooktest.Response{"allow": {Stdout: `{"permission_decision":"allow"}`}, "deny": {Stdout: `{"permission_decision":"deny","permission_decision_reason":"no"}`}, "ask": {Stdout: `{"permission_decision":"ask","permission_decision_reason":"sure?"}`}, "allow with updated input": {Stdout: `{"modified_args":{"command":"ls -la"},"permission_decision":"allow"}`}, "deny with updated input": {Stdout: `{"modified_args":{"command":"ls -la"},"permission_decision":"deny","permission_decision_reason":"no"}`}, "ask with updated input": {Stdout: `{"modified_args":{"command":"ls -la"},"permission_decision":"ask","permission_decision_reason":"sure?"}`}}},
		hooktest.HookCase{Hook: "posttool", Native: "PostToolUse", Payload: `{"hook_event_name":"PostToolUse","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"bash","tool_input":{"command":"ls"},"tool_result":{"result_type":"success","text_result_for_llm":"x"}}`, Event: `{"Agent":"copilot","Name":"PostToolUse","Session":"s1","Cwd":"","TranscriptPath":"","Tool":{"Name":"bash","Native":"bash","Input":{},"ID":"","Shell":"ls","MCP":false},"Result":{"Text":"x","Raw":{"result_type":"success","text_result_for_llm":"x"},"Error":"","FailureType":"","DurationMs":0,"IsInterrupt":false}}`, Responses: map[string]hooktest.Response{contextHook: {Stdout: `{"additional_context":"note"}`}, "context with updated output": {Stdout: `{"additional_context":"note","modified_result":{"result_type":"success","text_result_for_llm":"new"}}`}, "updated output only": {Stdout: `{"modified_result":{"result_type":"success","text_result_for_llm":"new"}}`}}},
		hooktest.HookCase{Hook: "posttoolfailure", Native: "PostToolUseFailure", Payload: `{"hook_event_name":"PostToolUseFailure","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"bash","tool_input":{"command":"ls"},"error":"boom"}`, Event: `{"Agent":"copilot","Name":"PostToolUseFailure","Session":"s1","Cwd":"","TranscriptPath":"","Tool":{"Name":"bash","Native":"bash","Input":{},"ID":"","Shell":"ls","MCP":false},"Result":{"Text":"","Raw":null,"Error":"boom","FailureType":"","DurationMs":0,"IsInterrupt":false}}`, Responses: map[string]hooktest.Response{contextHook: {Stdout: `retry with -f`, Exit: 2}}},
		hooktest.HookCase{Hook: "sessionstart", Native: "SessionStart", Payload: `{"hook_event_name":"SessionStart","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","source":"new"}`, Event: `{"Agent":"copilot","Name":"SessionStart","Session":"s1","Cwd":"","TranscriptPath":"","Life":{"Source":"new","Reason":"","Model":"","InitialPrompt":"","Background":false}}`, Responses: map[string]hooktest.Response{contextHook: {Stdout: `{"additional_context":"be careful"}`}, "empty context": {}}},
		hooktest.HookCase{Hook: "sessionend", Native: "SessionEnd", Payload: `{"hook_event_name":"SessionEnd","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","reason":"complete"}`, Event: `{"Agent":"copilot","Name":"SessionEnd","Session":"s1","Cwd":"","TranscriptPath":"","Life":{"Source":"","Reason":"complete","Model":"","InitialPrompt":"","Background":false}}`},
		hooktest.HookCase{Hook: "precompact", Native: "PreCompact", Payload: `{"hook_event_name":"PreCompact","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","trigger":"auto"}`, Event: `{"Agent":"copilot","Name":"PreCompact","Session":"s1","Cwd":"","TranscriptPath":"","Compact":{"Trigger":"auto","CustomInstructions":""}}`},
		hooktest.HookCase{Hook: "userprompt", Native: "UserPromptSubmit", Payload: `{"hook_event_name":"UserPromptSubmit","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","prompt":"hi"}`, Event: `{"Agent":"copilot","Name":"UserPromptSubmit","Session":"s1","Cwd":"","TranscriptPath":"","Prompt":"hi"}`},
		hooktest.HookCase{Hook: "stop", Native: "Stop", Payload: `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","stop_reason":"end_turn"}`, Event: `{"Agent":"copilot","Name":"Stop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"end_turn","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":""},"Subagent":null}`, Responses: map[string]hooktest.Response{followUpPrompt: {Stdout: blockRunTestsOutput}}},
		hooktest.HookCase{Hook: "subagentstart", Native: "SubagentStart", Payload: `{"hook_event_name":"SubagentStart","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","agent_name":"explore"}`, Event: `{"Agent":"copilot","Name":"SubagentStart","Session":"s1","Cwd":"","TranscriptPath":"","Subagent":{"ID":"","Type":"explore","Task":"","Summary":"","Status":"","TranscriptPath":"","LoopCount":0}}`},
		hooktest.HookCase{Hook: "subagentstop", Native: "SubagentStop", Payload: `{"hook_event_name":"SubagentStop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","agent_name":"explore","stop_reason":"end_turn","last_assistant_message":"done"}`, Event: `{"Agent":"copilot","Name":"SubagentStop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"end_turn","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":"done"},"Subagent":{"ID":"","Type":"explore","Task":"","Summary":"done","Status":"end_turn","TranscriptPath":"","LoopCount":0}}`, Responses: map[string]hooktest.Response{followUpPrompt: {Stdout: blockRunTestsOutput}}},
		hooktest.HookCase{Hook: "subagentstop", Native: "Stop", Payload: `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","agent_name":"explore","stop_reason":"end_turn"}`, Event: `{"Agent":"copilot","Name":"Stop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"end_turn","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":""},"Subagent":{"ID":"","Type":"explore","Task":"","Summary":"","Status":"end_turn","TranscriptPath":"","LoopCount":0}}`, Responses: map[string]hooktest.Response{followUpPrompt: {Stdout: blockRunTestsOutput}}},
	)
}

func TestPortableHooks_IgnoresCopilotStopScopedToASubagent(t *testing.T) {
	hooktest.CheckIgnored(t, copilotportable.Manifest(), "stop", "Stop", `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","agent_name":"explore","stop_reason":"end_turn"}`)
}

func TestPortableHooks_IgnoresCopilotStopOfTheMainAgent(t *testing.T) {
	hooktest.CheckIgnored(t, copilotportable.Manifest(), "subagentstop", "Stop", `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","stop_reason":"end_turn"}`)
}

func TestMapPreToolUse_EditFields(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    tools.EditInput
		native  string
	}{
		{name: "old_str and new_str", payload: editOldNewPayload, native: "edit", want: tools.EditInput{Path: "a.go", OldString: "x", NewString: "y"}},
		{name: "file_text", payload: editFileTextPayload, native: "str_replace_editor", want: tools.EditInput{Path: "a.go", Content: "package a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			native := hooktest.Decode[pretooluse.Event](t, pretooluse.Event{}.Target(), tt.payload)
			ev := copilotportable.MapPreToolUse(native)
			if ev.Tool.Name != tools.ToolEdit || ev.Tool.Native != tt.native {
				t.Fatalf("Tool name = %q, native = %q", ev.Tool.Name, ev.Tool.Native)
			}
			got, ok := ev.Tool.Input.AsEdit()
			if !ok || got != tt.want {
				t.Fatalf("AsEdit() = %+v, %v, want %+v", got, ok, tt.want)
			}
			raw := mustFields(t, ev.Tool.Input.Raw())
			for key, value := range mustFields(t, native.Input().Raw()) {
				if string(raw[key]) != string(value) {
					t.Fatalf("native field %s = %s, portable input %s", key, value, ev.Tool.Input.Raw())
				}
			}
		})
	}
}

func mustFields(t *testing.T, raw json.RawMessage) map[string]json.RawMessage {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	return fields
}
