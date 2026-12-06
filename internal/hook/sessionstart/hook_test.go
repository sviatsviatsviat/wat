package sessionstart_test

import (
	"context"
	"reflect"
	"testing"

	claudestart "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/session/sessionstart"
	copilotstart "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/session/sessionstart"
	cursorstart "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hook"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/hook/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/module"
)

var cases = []hooktest.Case{
	{Target: claudestart.Target(), Payload: `{"hook_event_name":"SessionStart","session_id":"s1","source":"startup","model":"m"}`},
	{Target: copilotstart.Target(), Payload: `{"hook_event_name":"SessionStart","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","source":"new"}`},
	{Target: cursorstart.Target(), Payload: `{"hook_event_name":"sessionStart","conversation_id":"c1","model":"m"}`},
}

func hookReturning(res *sessionstart.Result) sessionstart.Hook {
	return sessionstart.Hook{Name: "h", Run: func(context.Context, module.Env, sessionstart.Event) (*sessionstart.Result, error) {
		return res, nil
	}}
}

func TestHook_Targets(t *testing.T) {
	old := hook.UseHooks().OnSessionStart(func(context.Context, hook.SessionStartEvent, hook.SessionStartResults) (hook.SessionStartResult, error) {
		return nil, nil
	})
	hooktest.MatchTargets(t, sessionstart.Hook{Name: "h"}, old)
}

func TestHook_Contract(t *testing.T) {
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return sessionstart.Hook{Name: "h"}
		}
		return sessionstart.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e sessionstart.Event) (*sessionstart.Result, error) {
			return nil, run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		}}
	})
}

func TestHook_RunSeesTheEventOfTheRegistrationPath(t *testing.T) {
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			var want, got sessionstart.Event
			hooktest.Dispatch(t, c, hook.UseHooks().OnSessionStart(func(_ context.Context, e hook.SessionStartEvent, _ hook.SessionStartResults) (hook.SessionStartResult, error) {
				want = e
				return nil, nil
			}))
			hooktest.Invoke(t, sessionstart.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e sessionstart.Event) (*sessionstart.Result, error) {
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
		res  *sessionstart.Result
		old  func(hook.SessionStartResults) hook.SessionStartResult
	}{
		{"context", sessionstart.Context("be careful"), func(r hook.SessionStartResults) hook.SessionStartResult { return r.Context("be careful") }},
		{"empty context", sessionstart.Context(""), func(r hook.SessionStartResults) hook.SessionStartResult { return r.Context("") }},
	}
	for _, rc := range results {
		for _, c := range cases {
			t.Run(rc.name+"/"+c.Name(), func(t *testing.T) {
				got := hooktest.Invoke(t, hookReturning(rc.res), c)
				want := hooktest.Dispatch(t, c, hook.UseHooks().OnSessionStart(func(_ context.Context, _ hook.SessionStartEvent, r hook.SessionStartResults) (hook.SessionStartResult, error) {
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
		res    *sessionstart.Result
		target int // index into cases
		want   hooktest.Response
	}{
		{"claude context", sessionstart.Context("be careful"), 0, hooktest.Response{Stdout: `{"hookSpecificOutput":{"additionalContext":"be careful","hookEventName":"SessionStart"}}`}},
		{"copilot context", sessionstart.Context("be careful"), 1, hooktest.Response{Stdout: `{"additional_context":"be careful"}`}},
		{"cursor context", sessionstart.Context("be careful"), 2, hooktest.Response{Stdout: `{"additional_context":"be careful"}`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hooktest.Invoke(t, hookReturning(tt.res), cases[tt.target]); got != tt.want {
				t.Fatalf("response = %+v, want %+v", got, tt.want)
			}
		})
	}
}
