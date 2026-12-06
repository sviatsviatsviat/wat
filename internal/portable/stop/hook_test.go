package stop_test

import (
	"context"
	"testing"

	claudeportable "github.com/sviatsviatsviat/wat/internal/agent/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/agent/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/agent/cursor/portable"

	claudestop "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/stop/stopevent"
	copilotstop "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/agentstop"
	cursorstop "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/portable/stop"
)

var cases = []hooktest.Case{
	{Target: claudestop.Target(), Payload: `{"hook_event_name":"Stop","session_id":"s1","stop_hook_active":false,"last_assistant_message":"done"}`},
	{Target: copilotstop.Target(), Payload: `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","stop_reason":"end_turn"}`},
	{Target: cursorstop.Target(), Payload: `{"hook_event_name":"stop","conversation_id":"c1","status":"completed","loop_count":0}`},
}

func hookReturning(res *stop.Result) module.Hook {
	return newHook(func(context.Context, module.Env, stop.Event) (*stop.Result, error) {
		return res, nil
	})
}

func TestHook_Targets(t *testing.T) {
	hooktest.RequireTargets(t, newHook(nil), "claude/Stop", "copilot/Stop", "cursor/stop")
}

func TestHook_Contract(t *testing.T) {
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return newHook(nil)
		}
		return newHook(func(_ context.Context, _ module.Env, e stop.Event) (*stop.Result, error) {
			return nil, run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		})
	})
}

func TestHook_RunEvent(t *testing.T) {
	// The JSON of the Event that Run receives, by "agent/event".
	wantEvents := map[string]string{
		"claude/Stop":  `{"Agent":"claude","Name":"Stop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":"done"},"Subagent":null}`,
		"copilot/Stop": `{"Agent":"copilot","Name":"Stop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"end_turn","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":""},"Subagent":null}`,
		"cursor/stop":  `{"Agent":"cursor","Name":"stop","Session":"c1","Cwd":"","TranscriptPath":"","Turn":{"Status":"completed","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":""},"Subagent":null}`,
	}
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			var got stop.Event
			hooktest.Invoke(t, newHook(func(_ context.Context, _ module.Env, e stop.Event) (*stop.Result, error) {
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
		res  *stop.Result
	}{
		{"follow up", stop.FollowUp("run the tests")},
	}
	// The response each result produces for each case, by "result/agent/event".
	wantResponses := map[string]hooktest.Response{
		"follow up/claude/Stop":  {Stdout: `{"decision":"block","reason":"run the tests"}`},
		"follow up/copilot/Stop": {Stdout: `{"decision":"block","reason":"run the tests"}`},
		"follow up/cursor/stop":  {Stdout: `{"followup_message":"run the tests"}`},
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
		res    *stop.Result
		target int // index into cases
		want   hooktest.Response
	}{
		{"claude follow up", stop.FollowUp("run the tests"), 0, hooktest.Response{Stdout: `{"decision":"block","reason":"run the tests"}`}},
		{"copilot follow up", stop.FollowUp("run the tests"), 1, hooktest.Response{Stdout: `{"decision":"block","reason":"run the tests"}`}},
		{"cursor follow up", stop.FollowUp("run the tests"), 2, hooktest.Response{Stdout: `{"followup_message":"run the tests"}`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hooktest.Invoke(t, hookReturning(tt.res), cases[tt.target]); got != tt.want {
				t.Fatalf("response = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestHook_IgnoresCopilotStopScopedToASubagent(t *testing.T) {
	c := hooktest.Case{Target: copilotstop.Target(), Payload: `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","agent_name":"explore","stop_reason":"end_turn"}`}
	called := false
	h := newHook(func(context.Context, module.Env, stop.Event) (*stop.Result, error) {
		called = true
		return stop.FollowUp("run the tests"), nil
	})
	if got := hooktest.Invoke(t, h, c); got != (hooktest.Response{}) {
		t.Fatalf("response = %+v, want none", got)
	}
	if called {
		t.Fatal("Run was called for a Stop scoped to a subagent")
	}
}

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run stop.Run) module.Hook {
	mods := module.Resolve([]module.Module{{Name: "t", Hooks: []module.Hook{stop.Hook{Run: run}}}},
		claudeportable.Manifest(), copilotportable.Manifest(), cursorportable.Manifest())
	return mods[0].Hooks[0]
}
