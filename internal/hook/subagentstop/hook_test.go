package subagentstop_test

import (
	"context"
	"reflect"
	"testing"

	claudesub "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/agent/subagentstop"
	copilotstop "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/agentstop"
	copilotsub "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/subagentstop"
	cursorsub "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hook"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/hook/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/module"
)

var cases = []hooktest.Case{
	{Target: claudesub.Target(), Payload: `{"hook_event_name":"SubagentStop","session_id":"s1","agent_id":"a1","agent_type":"Explore","last_assistant_message":"done"}`},
	{Target: copilotsub.Target(), Payload: `{"hook_event_name":"SubagentStop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","agent_name":"explore","stop_reason":"end_turn","last_assistant_message":"done"}`},
	{Target: copilotstop.Target(), Payload: `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","agent_name":"explore","stop_reason":"end_turn"}`},
	{Target: cursorsub.Target(), Payload: `{"hook_event_name":"subagentStop","conversation_id":"c1","subagent_id":"a1","subagent_type":"explore","status":"completed","summary":"done"}`},
}

func hookReturning(res *subagentstop.Result) subagentstop.Hook {
	return subagentstop.Hook{Name: "h", Run: func(context.Context, module.Env, subagentstop.Event) (*subagentstop.Result, error) {
		return res, nil
	}}
}

func TestHook_Targets(t *testing.T) {
	old := hook.UseHooks().OnSubagentStop(func(context.Context, hook.StopEvent, hook.StopResults) (hook.StopResult, error) {
		return nil, nil
	})
	hooktest.MatchTargets(t, subagentstop.Hook{Name: "h"}, old)
}

func TestHook_Contract(t *testing.T) {
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return subagentstop.Hook{Name: "h"}
		}
		return subagentstop.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e subagentstop.Event) (*subagentstop.Result, error) {
			return nil, run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		}}
	})
}

func TestHook_RunSeesTheEventOfTheRegistrationPath(t *testing.T) {
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			var want, got subagentstop.Event
			hooktest.Dispatch(t, c, hook.UseHooks().OnSubagentStop(func(_ context.Context, e hook.StopEvent, _ hook.StopResults) (hook.StopResult, error) {
				want = e
				return nil, nil
			}))
			hooktest.Invoke(t, subagentstop.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e subagentstop.Event) (*subagentstop.Result, error) {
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
		res  *subagentstop.Result
		old  func(hook.StopResults) hook.StopResult
	}{
		{"follow up", subagentstop.FollowUp("run the tests"), func(r hook.StopResults) hook.StopResult { return r.FollowUp("run the tests") }},
	}
	for _, rc := range results {
		for _, c := range cases {
			t.Run(rc.name+"/"+c.Name(), func(t *testing.T) {
				got := hooktest.Invoke(t, hookReturning(rc.res), c)
				want := hooktest.Dispatch(t, c, hook.UseHooks().OnSubagentStop(func(_ context.Context, _ hook.StopEvent, r hook.StopResults) (hook.StopResult, error) {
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
		res    *subagentstop.Result
		target int // index into cases
		want   hooktest.Response
	}{
		{"claude follow up", subagentstop.FollowUp("run the tests"), 0, hooktest.Response{Stdout: `{"decision":"block","reason":"run the tests"}`}},
		{"copilot SubagentStop follow up", subagentstop.FollowUp("run the tests"), 1, hooktest.Response{Stdout: `{"decision":"block","reason":"run the tests"}`}},
		{"copilot subagent-scoped Stop follow up", subagentstop.FollowUp("run the tests"), 2, hooktest.Response{Stdout: `{"decision":"block","reason":"run the tests"}`}},
		{"cursor follow up", subagentstop.FollowUp("run the tests"), 3, hooktest.Response{Stdout: `{"followup_message":"run the tests"}`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hooktest.Invoke(t, hookReturning(tt.res), cases[tt.target]); got != tt.want {
				t.Fatalf("response = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestHook_IgnoresCopilotStopOfTheMainAgent(t *testing.T) {
	c := hooktest.Case{Target: copilotstop.Target(), Payload: `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","stop_reason":"end_turn"}`}
	called := false
	h := subagentstop.Hook{Name: "h", Run: func(context.Context, module.Env, subagentstop.Event) (*subagentstop.Result, error) {
		called = true
		return subagentstop.FollowUp("run the tests"), nil
	}}
	if got := hooktest.Invoke(t, h, c); got != (hooktest.Response{}) {
		t.Fatalf("response = %+v, want none", got)
	}
	if called {
		t.Fatal("Run was called for a Stop of the main agent")
	}
}
