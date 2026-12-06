package posttool_test

import (
	"context"
	"testing"

	claudeportable "github.com/sviatsviatsviat/wat/internal/agent/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/agent/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/agent/cursor/portable"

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
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return newHook(nil)
		}
		return newHook(func(_ context.Context, _ module.Env, e posttool.Event) (*posttool.Result, error) {
			return nil, run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		})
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
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			var got posttool.Event
			hooktest.Invoke(t, newHook(func(_ context.Context, _ module.Env, e posttool.Event) (*posttool.Result, error) {
				got = e
				return nil, nil
			}), c)
			hooktest.RequireEvent(t, got, wantEvents[c.Name()])
		})
	}
}

func TestHook_InvokeResults(t *testing.T) {
	results := []struct {
		name string
		res  *posttool.Result
	}{
		{"context", posttool.Context("note")},
		{"context with updated output", posttool.Context("note").WithUpdatedOutput("new")},
		{"updated output only", posttool.Context("").WithUpdatedOutput("new")},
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
	for _, rc := range results {
		for _, c := range cases {
			key := rc.name + "/" + c.Name()
			t.Run(key, func(t *testing.T) {
				want, ok := wantResponses[key]
				if !ok {
					t.Fatalf("no expected response for %s", key)
				}
				if got := hooktest.Invoke(t, hookReturning(rc.res), c); got != want {
					t.Fatalf("response = %+v, want %+v", got, want)
				}
			})
		}
	}
	if len(wantResponses) != len(results)*len(cases) {
		t.Fatalf("%d expected responses for %d results and %d cases", len(wantResponses), len(results), len(cases))
	}
}

func TestHook_InvokeOutput(t *testing.T) {
	tests := []struct {
		name   string
		res    *posttool.Result
		target int // index into cases
		want   hooktest.Response
	}{
		{"claude context and updated output", posttool.Context("note").WithUpdatedOutput("new"), 0, hooktest.Response{Stdout: `{"hookSpecificOutput":{"additionalContext":"note","hookEventName":"PostToolUse","updatedToolOutput":"new"}}`}},
		{"copilot context and updated output", posttool.Context("note").WithUpdatedOutput("new"), 1, hooktest.Response{Stdout: `{"additional_context":"note","modified_result":{"result_type":"success","text_result_for_llm":"new"}}`}},
		{"cursor postToolUse context and updated output", posttool.Context("note").WithUpdatedOutput("new"), 2, hooktest.Response{Stdout: `{"additional_context":"note","updated_mcp_tool_output":"new"}`}},
		{"cursor afterMCPExecution discards the result", posttool.Context("note").WithUpdatedOutput("new"), 3, hooktest.Response{}},
		{"cursor afterFileEdit discards the result", posttool.Context("note").WithUpdatedOutput("new"), 4, hooktest.Response{}},
		{"claude updated output only", posttool.Context("").WithUpdatedOutput("new"), 0, hooktest.Response{Stdout: `{"hookSpecificOutput":{"hookEventName":"PostToolUse","updatedToolOutput":"new"}}`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hooktest.Invoke(t, hookReturning(tt.res), cases[tt.target]); got != tt.want {
				t.Fatalf("response = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run posttool.Run) module.Hook {
	mods := module.Resolve([]module.Module{{Name: "t", Hooks: []module.Hook{posttool.Hook{Run: run}}}},
		claudeportable.Manifest(), copilotportable.Manifest(), cursorportable.Manifest())
	return mods[0].Hooks[0]
}
