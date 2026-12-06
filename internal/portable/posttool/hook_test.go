package posttool_test

import (
	"context"
	"testing"

	claudepost "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/posttooluse"
	copilotpost "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/posttooluse"
	cursoredit "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/afterfileedit"
	cursormcp "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/aftermcpexecution"
	cursorpost "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/portable/posttool"
)

var cases = []hooktest.Case{
	{Target: claudepost.Target(), Payload: `{"hook_event_name":"PostToolUse","session_id":"s1","tool_name":"Bash","tool_input":{"command":"ls"},"tool_response":{"stdout":"x"},"tool_use_id":"t1"}`},
	{Target: copilotpost.Target(), Payload: `{"hook_event_name":"PostToolUse","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"bash","tool_input":{"command":"ls"},"tool_result":{"result_type":"success","text_result_for_llm":"x"}}`},
	{Target: cursorpost.Target(), Payload: `{"hook_event_name":"postToolUse","conversation_id":"c1","tool_name":"MCP:search","tool_input":{"q":"a"},"tool_output":"x","tool_use_id":"t1","duration":5}`},
	{Target: cursormcp.Target(), Payload: `{"hook_event_name":"afterMCPExecution","conversation_id":"c1","tool_name":"search","tool_input":{"q":"a"},"result_json":"{}","duration":5}`},
	{Target: cursoredit.Target(), Payload: `{"hook_event_name":"afterFileEdit","conversation_id":"c1","file_path":"/w/a.go","edits":[{"old_string":"a","new_string":"b"}]}`},
}

func hookReturning(res *posttool.Result) module.Hook {
	return newHook(func(context.Context, module.Env, posttool.Event) (*posttool.Result, error) {
		return res, nil
	})
}

func TestHook_Targets(t *testing.T) {
	hooktest.RequireTargets(t, newHook(nil), "claude/PostToolUse", "copilot/PostToolUse", "cursor/postToolUse", "cursor/afterMCPExecution", "cursor/afterFileEdit")
}

func TestHook_Contract(t *testing.T) {
	hooktest.CheckContract(t, cases, hooktest.ObserveResult(newHook), func(e posttool.Event) hooktest.Observed {
		return hooktest.Observed{Agent: e.Agent, Name: e.Name}
	})
}

func TestHook_RunEvent(t *testing.T) {
	// The JSON of the Event that Run receives, by "agent/event".
	wantEvents := map[string]string{
		"claude/PostToolUse":       `{"Agent":"claude","Name":"PostToolUse","Session":"s1","Cwd":"","TranscriptPath":"","Tool":{"Name":"bash","Native":"Bash","Input":{},"ID":"t1","Shell":"ls","MCP":false},"Result":{"Text":"{\"stdout\":\"x\"}","Raw":{"stdout":"x"},"Error":"","FailureType":"","DurationMs":0,"IsInterrupt":false}}`,
		"copilot/PostToolUse":      `{"Agent":"copilot","Name":"PostToolUse","Session":"s1","Cwd":"","TranscriptPath":"","Tool":{"Name":"bash","Native":"bash","Input":{},"ID":"","Shell":"ls","MCP":false},"Result":{"Text":"x","Raw":{"result_type":"success","text_result_for_llm":"x"},"Error":"","FailureType":"","DurationMs":0,"IsInterrupt":false}}`,
		"cursor/postToolUse":       `{"Agent":"cursor","Name":"postToolUse","Session":"c1","Cwd":"","TranscriptPath":"","Tool":{"Name":"MCP:search","Native":"MCP:search","Input":{},"ID":"t1","Shell":"","MCP":true},"Result":{"Text":"x","Raw":null,"Error":"","FailureType":"","DurationMs":5,"IsInterrupt":false}}`,
		"cursor/afterMCPExecution": `{"Agent":"cursor","Name":"afterMCPExecution","Session":"c1","Cwd":"","TranscriptPath":"","Tool":{"Name":"search","Native":"afterMCPExecution","Input":{},"ID":"","Shell":"","MCP":true},"Result":{"Text":"","Raw":{},"Error":"","FailureType":"","DurationMs":5,"IsInterrupt":false}}`,
		"cursor/afterFileEdit":     `{"Agent":"cursor","Name":"afterFileEdit","Session":"c1","Cwd":"","TranscriptPath":"","Tool":{"Name":"edit","Native":"afterFileEdit","Input":{},"ID":"","Shell":"","MCP":false},"Result":{"Text":"","Raw":[{"old_string":"a","new_string":"b"}],"Error":"","FailureType":"","DurationMs":0,"IsInterrupt":false}}`,
	}
	hooktest.CheckEvents(t, cases, hooktest.ObserveResult(newHook), wantEvents)
}

func TestHook_InvokeResults(t *testing.T) {
	results := []hooktest.ResultCase[*posttool.Result]{
		{Name: "context", Result: posttool.Context("note")},
		{Name: "context with updated output", Result: posttool.Context("note").WithUpdatedOutput("new")},
		{Name: "updated output only", Result: posttool.Context("").WithUpdatedOutput("new")},
	}
	// The response each result produces for each case, by "result/agent/event".
	wantResponses := map[string]hooktest.Response{
		"context/claude/PostToolUse":                           {Stdout: `{"hookSpecificOutput":{"additionalContext":"note","hookEventName":"PostToolUse"}}`},
		"context/copilot/PostToolUse":                          {Stdout: `{"additional_context":"note"}`},
		"context/cursor/postToolUse":                           {Stdout: `{"additional_context":"note"}`},
		"context/cursor/afterMCPExecution":                     {},
		"context/cursor/afterFileEdit":                         {},
		"context with updated output/claude/PostToolUse":       {Stdout: `{"hookSpecificOutput":{"additionalContext":"note","hookEventName":"PostToolUse","updatedToolOutput":"new"}}`},
		"context with updated output/copilot/PostToolUse":      {Stdout: `{"additional_context":"note","modified_result":{"result_type":"success","text_result_for_llm":"new"}}`},
		"context with updated output/cursor/postToolUse":       {Stdout: `{"additional_context":"note","updated_mcp_tool_output":"new"}`},
		"context with updated output/cursor/afterMCPExecution": {},
		"context with updated output/cursor/afterFileEdit":     {},
		"updated output only/claude/PostToolUse":               {Stdout: `{"hookSpecificOutput":{"hookEventName":"PostToolUse","updatedToolOutput":"new"}}`},
		"updated output only/copilot/PostToolUse":              {Stdout: `{"modified_result":{"result_type":"success","text_result_for_llm":"new"}}`},
		"updated output only/cursor/postToolUse":               {Stdout: `{"updated_mcp_tool_output":"new"}`},
		"updated output only/cursor/afterMCPExecution":         {},
		"updated output only/cursor/afterFileEdit":             {},
	}
	hooktest.CheckResults(t, cases, results, hookReturning, wantResponses)
}

func TestHook_InvokeOutput(t *testing.T) {
	tests := []hooktest.OutputCase[*posttool.Result]{
		{Name: "claude context and updated output", Result: posttool.Context("note").WithUpdatedOutput("new"), Case: cases[0], Want: hooktest.Response{Stdout: `{"hookSpecificOutput":{"additionalContext":"note","hookEventName":"PostToolUse","updatedToolOutput":"new"}}`}},
		{Name: "copilot context and updated output", Result: posttool.Context("note").WithUpdatedOutput("new"), Case: cases[1], Want: hooktest.Response{Stdout: `{"additional_context":"note","modified_result":{"result_type":"success","text_result_for_llm":"new"}}`}},
		{Name: "cursor postToolUse context and updated output", Result: posttool.Context("note").WithUpdatedOutput("new"), Case: cases[2], Want: hooktest.Response{Stdout: `{"additional_context":"note","updated_mcp_tool_output":"new"}`}},
		{Name: "cursor afterMCPExecution discards the result", Result: posttool.Context("note").WithUpdatedOutput("new"), Case: cases[3], Want: hooktest.Response{}},
		{Name: "cursor afterFileEdit discards the result", Result: posttool.Context("note").WithUpdatedOutput("new"), Case: cases[4], Want: hooktest.Response{}},
		{Name: "claude updated output only", Result: posttool.Context("").WithUpdatedOutput("new"), Case: cases[0], Want: hooktest.Response{Stdout: `{"hookSpecificOutput":{"hookEventName":"PostToolUse","updatedToolOutput":"new"}}`}},
	}
	hooktest.CheckOutputs(t, tests, hookReturning)
}

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run posttool.Run) module.Hook {
	return hooktest.Resolve(posttool.Hook{Run: run})
}
