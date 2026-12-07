package portable_test

import (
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
	followUpPrompt = "follow up"
)

const (
	editOldNewPayload   = `{"hook_event_name":"PreToolUse","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"edit","tool_input":{"path":"a.go","old_str":"x","new_str":"y"}}`
	editFileTextPayload = `{"hook_event_name":"PreToolUse","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"str_replace_editor","tool_input":{"file_path":"a.go","file_text":"package a"}}`
)

func TestPortableHooks(t *testing.T) {
	hooktest.CheckHooks(t, copilotportable.Manifest(),
		hooktest.HookCase{Hook: "pretool", Native: "PreToolUse", Payload: `{"hook_event_name":"PreToolUse","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"bash","tool_input":{"command":"ls"}}`, Responses: map[string]hooktest.Response{"ask": {Stdout: `{"permission_decision":"ask","permission_decision_reason":"sure?"}`}}},
		hooktest.HookCase{Hook: "stop", Native: "Stop", Payload: `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","stop_reason":"end_turn"}`, Event: `{"Agent":"copilot","Name":"Stop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"end_turn","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":""},"Subagent":null}`, Responses: map[string]hooktest.Response{followUpPrompt: {Stdout: blockRunTestsOutput}}},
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
		})
	}
}
