package sessionend_test

import (
	"context"
	"reflect"
	"testing"

	claudeend "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/session/sessionend"
	copilotend "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/session/sessionend"
	cursorend "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/session/sessionend"
	"github.com/sviatsviatsviat/wat/internal/hook"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/hook/sessionend"
	"github.com/sviatsviatsviat/wat/internal/module"
)

var cases = []hooktest.Case{
	{Target: claudeend.Target(), Payload: `{"hook_event_name":"SessionEnd","session_id":"s1","reason":"clear"}`},
	{Target: copilotend.Target(), Payload: `{"hook_event_name":"SessionEnd","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","reason":"complete"}`},
	{Target: cursorend.Target(), Payload: `{"hook_event_name":"sessionEnd","conversation_id":"c1","reason":"completed"}`},
}

func TestHook_Targets(t *testing.T) {
	old := hook.UseHooks().OnSessionEnd(func(context.Context, hook.SessionEndEvent) error { return nil })
	hooktest.MatchTargets(t, sessionend.Hook{Name: "h"}, old)
}

func TestHook_Contract(t *testing.T) {
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return sessionend.Hook{Name: "h"}
		}
		return sessionend.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e sessionend.Event) error {
			return run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		}}
	})
}

func TestHook_RunSeesTheEventOfTheRegistrationPath(t *testing.T) {
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			var want, got sessionend.Event
			hooktest.Dispatch(t, c, hook.UseHooks().OnSessionEnd(func(_ context.Context, e hook.SessionEndEvent) error {
				want = e
				return nil
			}))
			hooktest.Invoke(t, sessionend.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e sessionend.Event) error {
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
