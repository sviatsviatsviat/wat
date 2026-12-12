package portable_test

import (
	"testing"

	cursorportable "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/portable"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestManifest(t *testing.T) {
	hooktest.CheckAgentManifest(t, "cursor", cursorportable.Manifest())
}

const (
	askOutput = `{"agent_message":"sure?","permission":"ask"}`
)

const (
	pretoolHook = "pretool"
)

const (
	askDecision = "ask"
)

func TestPortableHooks(t *testing.T) {
	hooktest.CheckHooks(t, cursorportable.Manifest(),
		hooktest.HookCase{Hook: pretoolHook, Native: "preToolUse", Payload: `{"hook_event_name":"preToolUse","conversation_id":"c1","tool_name":"Shell","tool_input":{"command":"ls"},"tool_use_id":"t1"}`, Responses: map[string]hooktest.Response{askDecision: {Stdout: askOutput}}},
		hooktest.HookCase{Hook: pretoolHook, Native: "beforeShellExecution", Payload: `{"hook_event_name":"beforeShellExecution","conversation_id":"c1","command":"ls"}`, Responses: map[string]hooktest.Response{askDecision: {Stdout: askOutput}}},
		hooktest.HookCase{Hook: pretoolHook, Native: "beforeMCPExecution", Payload: `{"hook_event_name":"beforeMCPExecution","conversation_id":"c1","tool_name":"mcp_tool","tool_input":{"a":1}}`, Responses: map[string]hooktest.Response{askDecision: {Stdout: askOutput}}},
		hooktest.HookCase{Hook: pretoolHook, Native: "beforeReadFile", Payload: `{"hook_event_name":"beforeReadFile","conversation_id":"c1","file_path":"/w/a.go","content":"x"}`, Responses: map[string]hooktest.Response{askDecision: {Stdout: `{"permission":"deny","user_message":"sure?"}`}}},
		hooktest.HookCase{Hook: "stop", Native: "stop", Payload: `{"hook_event_name":"stop","conversation_id":"c1","status":"completed","loop_count":0}`, Event: `{"Agent":"cursor","Name":"stop","Session":"c1","Cwd":"","TranscriptPath":"","Turn":{"Status":"completed","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":""},"Subagent":null}`, Responses: map[string]hooktest.Response{"follow up": {Stdout: `{"followup_message":"run the tests"}`}}},
		hooktest.HookCase{Hook: "subagentstop", Native: "subagentStop", Payload: `{"hook_event_name":"subagentStop","conversation_id":"c1","subagent_id":"a1","subagent_type":"explore","status":"completed","summary":"done"}`, Event: `{"Agent":"cursor","Name":"subagentStop","Session":"c1","Cwd":"","TranscriptPath":"","Turn":null,"Subagent":{"ID":"a1","Type":"explore","Task":"","Summary":"done","Status":"completed","TranscriptPath":"","LoopCount":0}}`, Responses: map[string]hooktest.Response{"follow up": {Stdout: `{"followup_message":"run the tests"}`}}},
	)
}
