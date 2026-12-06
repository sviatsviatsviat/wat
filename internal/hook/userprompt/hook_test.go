package userprompt_test

import (
	"context"
	"reflect"
	"testing"

	claudeprompt "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/prompt/userpromptsubmit"
	copilotprompt "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/prompt/userpromptsubmitted"
	cursorprompt "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/prompt/beforesubmitprompt"
	"github.com/sviatsviatsviat/wat/internal/hook"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/hook/userprompt"
	"github.com/sviatsviatsviat/wat/internal/module"
)

var cases = []hooktest.Case{
	{Target: claudeprompt.Target(), Payload: `{"hook_event_name":"UserPromptSubmit","session_id":"s1","prompt":"hi"}`},
	{Target: copilotprompt.Target(), Payload: `{"hook_event_name":"UserPromptSubmit","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","prompt":"hi"}`},
	{Target: cursorprompt.Target(), Payload: `{"hook_event_name":"beforeSubmitPrompt","conversation_id":"c1","prompt":"hi"}`},
}

func TestHook_Targets(t *testing.T) {
	old := hook.UseHooks().OnUserPrompt(func(context.Context, hook.UserPromptEvent) error { return nil })
	hooktest.MatchTargets(t, userprompt.Hook{Name: "h"}, old)
}

func TestHook_Contract(t *testing.T) {
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return userprompt.Hook{Name: "h"}
		}
		return userprompt.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e userprompt.Event) error {
			return run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		}}
	})
}

func TestHook_RunSeesTheEventOfTheRegistrationPath(t *testing.T) {
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			var want, got userprompt.Event
			hooktest.Dispatch(t, c, hook.UseHooks().OnUserPrompt(func(_ context.Context, e hook.UserPromptEvent) error {
				want = e
				return nil
			}))
			hooktest.Invoke(t, userprompt.Hook{Name: "h", Run: func(_ context.Context, _ module.Env, e userprompt.Event) error {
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
