package posttool_test

import (
	"context"
	"reflect"
	"testing"

	claudepost "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/posttooluse"
	copilotpost "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/posttooluse"
	cursoredit "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/afterfileedit"
	cursormcp "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/aftermcpexecution"
	cursorpost "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/hook"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/hook/posttool"
	"github.com/sviatsviatsviat/wat/internal/module"
)

var cases = []hooktest.Case{
	{Target: claudepost.Target(), Payload: `{"hook_event_name":"PostToolUse","session_id":"s1","tool_name":"Bash","tool_input":{"command":"ls"},"tool_response":{"stdout":"x"},"tool_use_id":"t1"}`},
	{Target: copilotpost.Target(), Payload: `{"hook_event_name":"PostToolUse","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"bash","tool_input":{"command":"ls"},"tool_result":{"result_type":"success","text_result_for_llm":"x"}}`},
	{Target: cursorpost.Target(), Payload: `{"hook_event_name":"postToolUse","conversation_id":"c1","tool_name":"MCP:search","tool_input":{"q":"a"},"tool_output":"x","tool_use_id":"t1","duration":5}`},
	{Target: cursormcp.Target(), Payload: `{"hook_event_name":"afterMCPExecution","conversation_id":"c1","tool_name":"search","tool_input":{"q":"a"},"result_json":"{}","duration":5}`},
	{Target: cursoredit.Target(), Payload: `{"hook_event_name":"afterFileEdit","conversation_id":"c1","file_path":"/w/a.go","edits":[{"old_string":"a","new_string":"b"}]}`},
}

func hookReturning(res *posttool.Result) posttool.Hook {
	return posttool.Hook{Name: "h", Run: func(context.Context, module.Env, posttool.Event) (*posttool.Result, error) {
		return res, nil
	}}
}

func TestHook_Targets(t *testing.T) {
	old := hook.UseHooks().OnPostTool(func(context.Context, hook.PostToolEvent, hook.PostToolResults) (hook.PostToolResult, error) {
		return nil, nil
	})
	hooktest.MatchTargets(t, posttool.Hook{Name: "h"}, old)
}

func TestHook_Contract(t *testing.T) {
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return posttool.Hook{Name: "h"}
		}
		return posttool.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e posttool.Event) (*posttool.Result, error) {
			return nil, run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		}}
	})
}

func TestHook_RunSeesTheEventOfTheRegistrationPath(t *testing.T) {
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			var want, got posttool.Event
			hooktest.Dispatch(t, c, hook.UseHooks().OnPostTool(func(_ context.Context, e hook.PostToolEvent, _ hook.PostToolResults) (hook.PostToolResult, error) {
				want = e
				return nil, nil
			}))
			hooktest.Invoke(t, posttool.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e posttool.Event) (*posttool.Result, error) {
				got = e
				return nil, nil
			}}, c)
			if want.Agent == "" {
				t.Fatal("the registration path did not run")
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Run saw %+v, the registration path saw %+v", got, want)
			}
		})
	}
}

func TestHook_InvokeMatchesRegistration(t *testing.T) {
	results := []struct {
		name string
		res  *posttool.Result
		old  func(hook.PostToolResults) hook.PostToolResult
	}{
		{"context", posttool.Context("note"), func(r hook.PostToolResults) hook.PostToolResult { return r.Context("note") }},
		{"context with updated output", posttool.Context("note").WithUpdatedOutput("new"), func(r hook.PostToolResults) hook.PostToolResult { return r.Context("note").WithUpdatedOutput("new") }},
		{"updated output only", posttool.Context("").WithUpdatedOutput("new"), func(r hook.PostToolResults) hook.PostToolResult { return r.Context("").WithUpdatedOutput("new") }},
	}
	for _, rc := range results {
		for _, c := range cases {
			t.Run(rc.name+"/"+c.Name(), func(t *testing.T) {
				got := hooktest.Invoke(t, hookReturning(rc.res), c)
				want := hooktest.Dispatch(t, c, hook.UseHooks().OnPostTool(func(_ context.Context, _ hook.PostToolEvent, r hook.PostToolResults) (hook.PostToolResult, error) {
					return rc.old(r), nil
				}))
				if got != want {
					t.Fatalf("Invoke wrote %+v, the registration path wrote %+v", got, want)
				}
			})
		}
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
