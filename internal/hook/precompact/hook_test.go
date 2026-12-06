package precompact_test

import (
	"context"
	"reflect"
	"testing"

	claudecompact "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/compact/precompact"
	copilotcompact "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/compact/precompact"
	cursorcompact "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/hook"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/hook/precompact"
	"github.com/sviatsviatsviat/wat/internal/module"
)

var cases = []hooktest.Case{
	{Target: claudecompact.Target(), Payload: `{"hook_event_name":"PreCompact","session_id":"s1","trigger":"auto"}`},
	{Target: copilotcompact.Target(), Payload: `{"hook_event_name":"PreCompact","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","trigger":"auto"}`},
	{Target: cursorcompact.Target(), Payload: `{"hook_event_name":"preCompact","conversation_id":"c1","trigger":"auto"}`},
}

func TestHook_Targets(t *testing.T) {
	old := hook.UseHooks().OnPreCompact(func(context.Context, hook.PreCompactEvent) error { return nil })
	hooktest.MatchTargets(t, precompact.Hook{Name: "h"}, old)
}

func TestHook_Contract(t *testing.T) {
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return precompact.Hook{Name: "h"}
		}
		return precompact.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e precompact.Event) error {
			return run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		}}
	})
}

func TestHook_RunSeesTheEventOfTheRegistrationPath(t *testing.T) {
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			var want, got precompact.Event
			hooktest.Dispatch(t, c, hook.UseHooks().OnPreCompact(func(_ context.Context, e hook.PreCompactEvent) error {
				want = e
				return nil
			}))
			hooktest.Invoke(t, precompact.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e precompact.Event) error {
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
