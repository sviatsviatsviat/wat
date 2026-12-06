package pretool_test

import (
	"context"
	"testing"

	claudepre "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/pretooluse"
	copilotpre "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/pretooluse"
	cursormcp "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforemcpexecution"
	cursorread "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforereadfile"
	cursorshell "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforeshellexecution"
	cursorpre "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hook"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/hook/pretool"
	"github.com/sviatsviatsviat/wat/internal/module"
)

var cases = []hooktest.Case{
	{Target: claudepre.Target(), Payload: `{"hook_event_name":"PreToolUse","session_id":"s1","tool_name":"Bash","tool_input":{"command":"ls"},"tool_use_id":"t1"}`},
	{Target: copilotpre.Target(), Payload: `{"hook_event_name":"PreToolUse","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"bash","tool_input":{"command":"ls"}}`},
	{Target: cursorpre.Target(), Payload: `{"hook_event_name":"preToolUse","conversation_id":"c1","tool_name":"Shell","tool_input":{"command":"ls"},"tool_use_id":"t1"}`},
	{Target: cursorshell.Target(), Payload: `{"hook_event_name":"beforeShellExecution","conversation_id":"c1","command":"ls"}`},
	{Target: cursormcp.Target(), Payload: `{"hook_event_name":"beforeMCPExecution","conversation_id":"c1","tool_name":"mcp_tool","tool_input":{"a":1}}`},
	{Target: cursorread.Target(), Payload: `{"hook_event_name":"beforeReadFile","conversation_id":"c1","file_path":"/w/a.go","content":"x"}`},
}

func hookReturning(res *pretool.Result) pretool.Hook {
	return pretool.Hook{Name: "h", Run: func(context.Context, module.Env, pretool.Event) (*pretool.Result, error) {
		return res, nil
	}}
}

func TestHook_Targets(t *testing.T) {
	old := hook.UseHooks().OnPreTool(func(context.Context, hook.PreToolEvent, hook.PreToolResults) (hook.PreToolResult, error) {
		return nil, nil
	})
	hooktest.MatchTargets(t, pretool.Hook{Name: "h"}, old)
}

func TestHook_Contract(t *testing.T) {
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return pretool.Hook{Name: "h"}
		}
		return pretool.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e pretool.Event) (*pretool.Result, error) {
			return nil, run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		}}
	})
}

func TestHook_InvokeMatchesRegistration(t *testing.T) {
	input := map[string]any{"command": "ls -la"}
	results := []struct {
		name string
		res  *pretool.Result
		old  func(hook.PreToolResults) hook.PreToolResult
	}{
		{"allow", pretool.Allow(), func(r hook.PreToolResults) hook.PreToolResult { return r.Allow() }},
		{"deny", pretool.Deny("no"), func(r hook.PreToolResults) hook.PreToolResult { return r.Deny("no") }},
		{"ask", pretool.Ask("sure?"), func(r hook.PreToolResults) hook.PreToolResult { return r.Ask("sure?") }},
		{"allow with updated input", pretool.Allow().WithUpdatedInput(input), func(r hook.PreToolResults) hook.PreToolResult {
			return r.Allow().WithUpdatedInput(input)
		}},
		{"deny with updated input", pretool.Deny("no").WithUpdatedInput(input), func(r hook.PreToolResults) hook.PreToolResult {
			return r.Deny("no").WithUpdatedInput(input)
		}},
		{"ask with updated input", pretool.Ask("sure?").WithUpdatedInput(input), func(r hook.PreToolResults) hook.PreToolResult {
			return r.Ask("sure?").WithUpdatedInput(input)
		}},
	}
	for _, rc := range results {
		for _, c := range cases {
			t.Run(rc.name+"/"+c.Name(), func(t *testing.T) {
				got := hooktest.Invoke(t, hookReturning(rc.res), c)
				want := hooktest.Dispatch(t, c, hook.UseHooks().OnPreTool(func(_ context.Context, _ hook.PreToolEvent, r hook.PreToolResults) (hook.PreToolResult, error) {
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
	input := map[string]any{"command": "ls -la"}
	deny := pretool.Deny("no").WithUpdatedInput(input)
	ask := pretool.Ask("sure?")
	tests := []struct {
		name   string
		res    *pretool.Result
		target int // index into cases
		want   hooktest.Response
	}{
		{"claude deny with updated input", deny, 0, hooktest.Response{Stdout: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"no","updatedInput":{"command":"ls -la"}}}`}},
		{"copilot deny with updated input", deny, 1, hooktest.Response{Stdout: `{"modified_args":{"command":"ls -la"},"permission_decision":"deny","permission_decision_reason":"no"}`}},
		{"cursor preToolUse deny with updated input", deny, 2, hooktest.Response{Stdout: `{"agent_message":"no","permission":"deny","updated_input":{"command":"ls -la"}}`, Exit: 2}},
		{"cursor preToolUse ask is encoded though not enforced", ask, 2, hooktest.Response{Stdout: `{"agent_message":"sure?","permission":"ask"}`}},
		{"cursor beforeShellExecution ask", ask, 3, hooktest.Response{Stdout: `{"agent_message":"sure?","permission":"ask"}`}},
		{"cursor beforeReadFile deny drops updated input", deny, 5, hooktest.Response{Stdout: `{"permission":"deny","user_message":"no"}`}},
		{"cursor beforeReadFile ask is a denial", ask, 5, hooktest.Response{Stdout: `{"permission":"deny","user_message":"sure?"}`}},
		{"claude allow", pretool.Allow(), 0, hooktest.Response{Stdout: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"allow"}}`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hooktest.Invoke(t, hookReturning(tt.res), cases[tt.target]); got != tt.want {
				t.Fatalf("response = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestHook_InvalidDecision(t *testing.T) {
	for _, res := range []*pretool.Result{{}, {Decision: "maybe"}, {UpdatedInput: map[string]any{"a": 1}}} {
		for _, c := range cases {
			out, err := hookReturning(res).Invoke(context.Background(), nil, c.Target, hooktest.Decode(t, c))
			if err == nil || out != nil {
				t.Fatalf("%s %+v: Invoke = (%v, %v), want an error", c.Name(), res, out, err)
			}
		}
	}
}

func TestResult_WithUpdatedInputDoesNotMutate(t *testing.T) {
	base := pretool.Deny("no")
	input := map[string]any{"a": 1}
	got := base.WithUpdatedInput(input)
	if base.UpdatedInput != nil {
		t.Fatalf("receiver mutated: %+v", base)
	}
	if got == base || got.Decision != pretool.DecisionDeny || got.Reason != "no" || got.UpdatedInput["a"] != 1 {
		t.Fatalf("copy = %+v", got)
	}
	if len(input) != 1 {
		t.Fatalf("input mutated: %v", input)
	}
}
