package portable_test

import (
	"testing"

	cursorportable "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/portable"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	allowOutput             = `{"permission":"allow"}`
	allowUpdatedInputOutput = `{"permission":"allow","updated_input":{"command":"ls -la"}}`
	askOutput               = `{"agent_message":"sure?","permission":"ask"}`
	askUpdatedInputOutput   = `{"agent_message":"sure?","permission":"ask","updated_input":{"command":"ls -la"}}`
	denyOutput              = `{"agent_message":"no","permission":"deny"}`
	denyUpdatedInputOutput  = `{"agent_message":"no","permission":"deny","updated_input":{"command":"ls -la"}}`
)

const (
	pretoolHook = "pretool"
)

const (
	denyWithUpdatedInput = "deny with updated input"
)

const (
	denyDecision = "deny"
)

const (
	askWithUpdatedInput = "ask with updated input"
	updatedOutputOnly   = "updated output only"
)

const (
	askDecision  = "ask"
	posttoolHook = "posttool"
)

const (
	allowWithUpdatedInput    = "allow with updated input"
	contextWithUpdatedOutput = "context with updated output"
)

const (
	allowDecision = "allow"
	contextHook   = "context"
)

func TestPortableHooks(t *testing.T) {
	hooktest.CheckHooks(t, cursorportable.Manifest(),
		hooktest.HookCase{Hook: pretoolHook, Native: "preToolUse", Payload: `{"hook_event_name":"preToolUse","conversation_id":"c1","tool_name":"Shell","tool_input":{"command":"ls"},"tool_use_id":"t1"}`, Responses: map[string]hooktest.Response{allowDecision: {Stdout: allowOutput}, denyDecision: {Stdout: denyOutput, Exit: 2}, askDecision: {Stdout: askOutput}, allowWithUpdatedInput: {Stdout: allowUpdatedInputOutput}, denyWithUpdatedInput: {Stdout: denyUpdatedInputOutput, Exit: 2}, askWithUpdatedInput: {Stdout: askUpdatedInputOutput}}},
		hooktest.HookCase{Hook: pretoolHook, Native: "beforeShellExecution", Payload: `{"hook_event_name":"beforeShellExecution","conversation_id":"c1","command":"ls"}`, Responses: map[string]hooktest.Response{allowDecision: {Stdout: allowOutput}, denyDecision: {Stdout: denyOutput, Exit: 2}, askDecision: {Stdout: askOutput}, allowWithUpdatedInput: {Stdout: allowUpdatedInputOutput}, denyWithUpdatedInput: {Stdout: denyUpdatedInputOutput, Exit: 2}, askWithUpdatedInput: {Stdout: askUpdatedInputOutput}}},
		hooktest.HookCase{Hook: pretoolHook, Native: "beforeMCPExecution", Payload: `{"hook_event_name":"beforeMCPExecution","conversation_id":"c1","tool_name":"mcp_tool","tool_input":{"a":1}}`, Responses: map[string]hooktest.Response{allowDecision: {Stdout: allowOutput}, denyDecision: {Stdout: denyOutput, Exit: 2}, askDecision: {Stdout: askOutput}, allowWithUpdatedInput: {Stdout: allowUpdatedInputOutput}, denyWithUpdatedInput: {Stdout: denyUpdatedInputOutput, Exit: 2}, askWithUpdatedInput: {Stdout: askUpdatedInputOutput}}},
		hooktest.HookCase{Hook: pretoolHook, Native: "beforeReadFile", Payload: `{"hook_event_name":"beforeReadFile","conversation_id":"c1","file_path":"/w/a.go","content":"x"}`, Responses: map[string]hooktest.Response{allowDecision: {Stdout: allowOutput}, denyDecision: {Stdout: `{"permission":"deny","user_message":"no"}`}, askDecision: {Stdout: `{"permission":"deny","user_message":"sure?"}`}, allowWithUpdatedInput: {Stdout: allowUpdatedInputOutput}, denyWithUpdatedInput: {Stdout: `{"permission":"deny","user_message":"no"}`}, askWithUpdatedInput: {Stdout: `{"permission":"deny","user_message":"sure?"}`}}},
		hooktest.HookCase{Hook: posttoolHook, Native: "postToolUse", Payload: `{"hook_event_name":"postToolUse","conversation_id":"c1","tool_name":"MCP:search","tool_input":{"q":"a"},"tool_output":"x","tool_use_id":"t1","duration":5}`, Event: `{"Agent":"cursor","Name":"postToolUse","Session":"c1","Cwd":"","TranscriptPath":"","Tool":{"Name":"MCP:search","Native":"MCP:search","Input":{},"ID":"t1","Shell":"","MCP":true},"Result":{"Text":"x","Raw":null,"Error":"","FailureType":"","DurationMs":5,"IsInterrupt":false}}`, Responses: map[string]hooktest.Response{contextHook: {Stdout: `{"additional_context":"note"}`}, contextWithUpdatedOutput: {Stdout: `{"additional_context":"note","updated_mcp_tool_output":"new"}`}, updatedOutputOnly: {Stdout: `{"updated_mcp_tool_output":"new"}`}}},
		hooktest.HookCase{Hook: posttoolHook, Native: "afterMCPExecution", Payload: `{"hook_event_name":"afterMCPExecution","conversation_id":"c1","tool_name":"search","tool_input":{"q":"a"},"result_json":"{}","duration":5}`, Event: `{"Agent":"cursor","Name":"afterMCPExecution","Session":"c1","Cwd":"","TranscriptPath":"","Tool":{"Name":"search","Native":"afterMCPExecution","Input":{},"ID":"","Shell":"","MCP":true},"Result":{"Text":"","Raw":{},"Error":"","FailureType":"","DurationMs":5,"IsInterrupt":false}}`, Responses: map[string]hooktest.Response{contextHook: {}, contextWithUpdatedOutput: {}, updatedOutputOnly: {}}},
		hooktest.HookCase{Hook: posttoolHook, Native: "afterFileEdit", Payload: `{"hook_event_name":"afterFileEdit","conversation_id":"c1","file_path":"/w/a.go","edits":[{"old_string":"a","new_string":"b"}]}`, Event: `{"Agent":"cursor","Name":"afterFileEdit","Session":"c1","Cwd":"","TranscriptPath":"","Tool":{"Name":"edit","Native":"afterFileEdit","Input":{},"ID":"","Shell":"","MCP":false},"Result":{"Text":"","Raw":[{"old_string":"a","new_string":"b"}],"Error":"","FailureType":"","DurationMs":0,"IsInterrupt":false}}`, Responses: map[string]hooktest.Response{contextHook: {}, contextWithUpdatedOutput: {}, updatedOutputOnly: {}}},
		hooktest.HookCase{Hook: "posttoolfailure", Native: "postToolUseFailure", Payload: `{"hook_event_name":"postToolUseFailure","conversation_id":"c1","tool_name":"Shell","tool_input":{"command":"ls"},"tool_use_id":"t1","error_message":"boom"}`, Event: `{"Agent":"cursor","Name":"postToolUseFailure","Session":"c1","Cwd":"","TranscriptPath":"","Tool":{"Name":"bash","Native":"Shell","Input":{},"ID":"t1","Shell":"ls","MCP":false},"Result":{"Text":"","Raw":null,"Error":"boom","FailureType":"","DurationMs":0,"IsInterrupt":false}}`, Responses: map[string]hooktest.Response{contextHook: {}}},
		hooktest.HookCase{Hook: "sessionstart", Native: "sessionStart", Payload: `{"hook_event_name":"sessionStart","conversation_id":"c1","model":"m"}`, Event: `{"Agent":"cursor","Name":"sessionStart","Session":"c1","Cwd":"","TranscriptPath":"","Life":{"Source":"","Reason":"","Model":"m","InitialPrompt":"","Background":false}}`, Responses: map[string]hooktest.Response{contextHook: {Stdout: `{"additional_context":"be careful"}`}, "empty context": {}}},
		hooktest.HookCase{Hook: "sessionend", Native: "sessionEnd", Payload: `{"hook_event_name":"sessionEnd","conversation_id":"c1","reason":"completed"}`, Event: `{"Agent":"cursor","Name":"sessionEnd","Session":"c1","Cwd":"","TranscriptPath":"","Life":{"Source":"","Reason":"completed","Model":"","InitialPrompt":"","Background":false}}`},
		hooktest.HookCase{Hook: "precompact", Native: "preCompact", Payload: `{"hook_event_name":"preCompact","conversation_id":"c1","trigger":"auto"}`, Event: `{"Agent":"cursor","Name":"preCompact","Session":"c1","Cwd":"","TranscriptPath":"","Compact":{"Trigger":"auto","CustomInstructions":""}}`},
		hooktest.HookCase{Hook: "userprompt", Native: "beforeSubmitPrompt", Payload: `{"hook_event_name":"beforeSubmitPrompt","conversation_id":"c1","prompt":"hi"}`, Event: `{"Agent":"cursor","Name":"beforeSubmitPrompt","Session":"c1","Cwd":"","TranscriptPath":"","Prompt":"hi"}`},
		hooktest.HookCase{Hook: "stop", Native: "stop", Payload: `{"hook_event_name":"stop","conversation_id":"c1","status":"completed","loop_count":0}`, Event: `{"Agent":"cursor","Name":"stop","Session":"c1","Cwd":"","TranscriptPath":"","Turn":{"Status":"completed","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":""},"Subagent":null}`, Responses: map[string]hooktest.Response{"follow up": {Stdout: `{"followup_message":"run the tests"}`}}},
		hooktest.HookCase{Hook: "subagentstart", Native: "subagentStart", Payload: `{"hook_event_name":"subagentStart","conversation_id":"c1","subagent_id":"a1","subagent_type":"explore","task":"look"}`, Event: `{"Agent":"cursor","Name":"subagentStart","Session":"c1","Cwd":"","TranscriptPath":"","Subagent":{"ID":"a1","Type":"explore","Task":"look","Summary":"","Status":"","TranscriptPath":"","LoopCount":0}}`},
		hooktest.HookCase{Hook: "subagentstop", Native: "subagentStop", Payload: `{"hook_event_name":"subagentStop","conversation_id":"c1","subagent_id":"a1","subagent_type":"explore","status":"completed","summary":"done"}`, Event: `{"Agent":"cursor","Name":"subagentStop","Session":"c1","Cwd":"","TranscriptPath":"","Turn":null,"Subagent":{"ID":"a1","Type":"explore","Task":"","Summary":"done","Status":"completed","TranscriptPath":"","LoopCount":0}}`, Responses: map[string]hooktest.Response{"follow up": {Stdout: `{"followup_message":"run the tests"}`}}},
	)
}
