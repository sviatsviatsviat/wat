package subagentstart_test

import (
	"context"
	"reflect"
	"testing"

	claudesub "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/agent/subagentstart"
	copilotsub "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/subagentstart"
	cursorsub "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/hook"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/hook/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/module"
)

var cases = []hooktest.Case{
	{Target: claudesub.Target(), Payload: `{"hook_event_name":"SubagentStart","session_id":"s1","agent_id":"a1","agent_type":"Explore"}`},
	{Target: copilotsub.Target(), Payload: `{"hook_event_name":"SubagentStart","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","agent_name":"explore"}`},
	{Target: cursorsub.Target(), Payload: `{"hook_event_name":"subagentStart","conversation_id":"c1","subagent_id":"a1","subagent_type":"explore","task":"look"}`},
}

func TestHook_Targets(t *testing.T) {
	old := hook.UseHooks().OnSubagentStart(func(context.Context, hook.SubagentStartEvent) error { return nil })
	hooktest.MatchTargets(t, subagentstart.Hook{Name: "h"}, old)
}

func TestHook_Contract(t *testing.T) {
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return subagentstart.Hook{Name: "h"}
		}
		return subagentstart.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e subagentstart.Event) error {
			return run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		}}
	})
}

func TestHook_RunSeesTheEventOfTheRegistrationPath(t *testing.T) {
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			var want, got subagentstart.Event
			hooktest.Dispatch(t, c, hook.UseHooks().OnSubagentStart(func(_ context.Context, e hook.SubagentStartEvent) error {
				want = e
				return nil
			}))
			hooktest.Invoke(t, subagentstart.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e subagentstart.Event) error {
				got = e
				return nil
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
