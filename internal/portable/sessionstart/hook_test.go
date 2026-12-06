package sessionstart_test

import (
	"context"
	"testing"

	claudeportable "github.com/sviatsviatsviat/wat/internal/agent/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/agent/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/agent/cursor/portable"

	claudestart "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/session/sessionstart"
	copilotstart "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/session/sessionstart"
	cursorstart "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/portable/sessionstart"
)

var cases = []hooktest.Case{
	{Target: claudestart.Target(), Payload: `{"hook_event_name":"SessionStart","session_id":"s1","source":"startup","model":"m"}`},
	{Target: copilotstart.Target(), Payload: `{"hook_event_name":"SessionStart","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","source":"new"}`},
	{Target: cursorstart.Target(), Payload: `{"hook_event_name":"sessionStart","conversation_id":"c1","model":"m"}`},
}

func hookReturning(res *sessionstart.Result) module.Hook {
	return newHook(func(context.Context, module.Env, sessionstart.Event) (*sessionstart.Result, error) {
		return res, nil
	})
}

func TestHook_Targets(t *testing.T) {
	hooktest.RequireTargets(t, newHook(nil), "claude/SessionStart", "copilot/SessionStart", "cursor/sessionStart")
}

func TestHook_Contract(t *testing.T) {
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return newHook(nil)
		}
		return newHook(func(_ context.Context, _ module.Env, e sessionstart.Event) (*sessionstart.Result, error) {
			return nil, run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		})
	})
}

func TestHook_RunEvent(t *testing.T) {
	// The JSON of the Event that Run receives, by "agent/event".
	wantEvents := map[string]string{
		"claude/SessionStart":  `{"Agent":"claude","Name":"SessionStart","Session":"s1","Cwd":"","TranscriptPath":"","Life":{"Source":"startup","Reason":"","Model":"m","InitialPrompt":"","Background":false}}`,
		"copilot/SessionStart": `{"Agent":"copilot","Name":"SessionStart","Session":"s1","Cwd":"","TranscriptPath":"","Life":{"Source":"new","Reason":"","Model":"","InitialPrompt":"","Background":false}}`,
		"cursor/sessionStart":  `{"Agent":"cursor","Name":"sessionStart","Session":"c1","Cwd":"","TranscriptPath":"","Life":{"Source":"","Reason":"","Model":"m","InitialPrompt":"","Background":false}}`,
	}
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			var got sessionstart.Event
			hooktest.Invoke(t, newHook(func(_ context.Context, _ module.Env, e sessionstart.Event) (*sessionstart.Result, error) {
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
		res  *sessionstart.Result
	}{
		{"context", sessionstart.Context("be careful")},
		{"empty context", sessionstart.Context("")},
	}
	// The response each result produces for each case, by "result/agent/event".
	wantResponses := map[string]hooktest.Response{
		"context/claude/SessionStart":        {Stdout: `{"hookSpecificOutput":{"additionalContext":"be careful","hookEventName":"SessionStart"}}`},
		"context/copilot/SessionStart":       {Stdout: `{"additional_context":"be careful"}`},
		"context/cursor/sessionStart":        {Stdout: `{"additional_context":"be careful"}`},
		"empty context/claude/SessionStart":  {},
		"empty context/copilot/SessionStart": {},
		"empty context/cursor/sessionStart":  {},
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

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run sessionstart.Run) module.Hook {
	mods := module.Resolve([]module.Module{{Name: "t", Hooks: []module.Hook{sessionstart.Hook{Run: run}}}},
		claudeportable.Manifest(), copilotportable.Manifest(), cursorportable.Manifest())
	return mods[0].Hooks[0]
}
