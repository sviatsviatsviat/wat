package posttoolfailure_test

import (
	"context"
	"reflect"
	"testing"

	claudefail "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/posttoolusefailure"
	copilotfail "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/posttoolusefailure"
	cursorfail "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/hook"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/hook/posttoolfailure"
	"github.com/sviatsviatsviat/wat/internal/module"
)

var cases = []hooktest.Case{
	{Target: claudefail.Target(), Payload: `{"hook_event_name":"PostToolUseFailure","session_id":"s1","tool_name":"Bash","tool_input":{"command":"ls"},"tool_use_id":"t1","error":"boom"}`},
	{Target: copilotfail.Target(), Payload: `{"hook_event_name":"PostToolUseFailure","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"bash","tool_input":{"command":"ls"},"error":"boom"}`},
	{Target: cursorfail.Target(), Payload: `{"hook_event_name":"postToolUseFailure","conversation_id":"c1","tool_name":"Shell","tool_input":{"command":"ls"},"tool_use_id":"t1","error_message":"boom"}`},
}

func hookReturning(res *posttoolfailure.Result) posttoolfailure.Hook {
	return posttoolfailure.Hook{Name: "h", Run: func(context.Context, module.Env, posttoolfailure.Event) (*posttoolfailure.Result, error) {
		return res, nil
	}}
}

func TestHook_Targets(t *testing.T) {
	old := hook.UseHooks().OnPostToolFailure(func(context.Context, hook.PostToolFailureEvent, hook.PostToolFailureResults) (hook.PostToolFailureResult, error) {
		return nil, nil
	})
	hooktest.MatchTargets(t, posttoolfailure.Hook{Name: "h"}, old)
}

func TestHook_Contract(t *testing.T) {
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return posttoolfailure.Hook{Name: "h"}
		}
		return posttoolfailure.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e posttoolfailure.Event) (*posttoolfailure.Result, error) {
			return nil, run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		}}
	})
}

func TestHook_RunSeesTheEventOfTheRegistrationPath(t *testing.T) {
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			var want, got posttoolfailure.Event
			hooktest.Dispatch(t, c, hook.UseHooks().OnPostToolFailure(func(_ context.Context, e hook.PostToolFailureEvent, _ hook.PostToolFailureResults) (hook.PostToolFailureResult, error) {
				want = e
				return nil, nil
			}))
			hooktest.Invoke(t, posttoolfailure.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e posttoolfailure.Event) (*posttoolfailure.Result, error) {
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
		res  *posttoolfailure.Result
		old  func(hook.PostToolFailureResults) hook.PostToolFailureResult
	}{
		{"context", posttoolfailure.Context("retry with -f"), func(r hook.PostToolFailureResults) hook.PostToolFailureResult { return r.Context("retry with -f") }},
	}
	for _, rc := range results {
		for _, c := range cases {
			t.Run(rc.name+"/"+c.Name(), func(t *testing.T) {
				got := hooktest.Invoke(t, hookReturning(rc.res), c)
				want := hooktest.Dispatch(t, c, hook.UseHooks().OnPostToolFailure(func(_ context.Context, _ hook.PostToolFailureEvent, r hook.PostToolFailureResults) (hook.PostToolFailureResult, error) {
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
		res    *posttoolfailure.Result
		target int // index into cases
		want   hooktest.Response
	}{
		{"claude context", posttoolfailure.Context("retry with -f"), 0, hooktest.Response{Stdout: `{"hookSpecificOutput":{"additionalContext":"retry with -f","hookEventName":"PostToolUseFailure"}}`}},
		{"copilot context", posttoolfailure.Context("retry with -f"), 1, hooktest.Response{Stdout: `retry with -f`, Exit: 2}},
		{"cursor discards the result", posttoolfailure.Context("retry with -f"), 2, hooktest.Response{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hooktest.Invoke(t, hookReturning(tt.res), cases[tt.target]); got != tt.want {
				t.Fatalf("response = %+v, want %+v", got, tt.want)
			}
		})
	}
}
