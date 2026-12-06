package subagentstop_test

import (
	"context"
	"testing"

	claudeportable "github.com/sviatsviatsviat/wat/internal/agent/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/agent/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/agent/cursor/portable"

	claudesub "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/agent/subagentstop"
	copilotstop "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/agentstop"
	copilotsub "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/subagentstop"
	cursorsub "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/portable/subagentstop"
)

var cases = []hooktest.Case{
	{Target: claudesub.Target(), Payload: `{"hook_event_name":"SubagentStop","session_id":"s1","agent_id":"a1","agent_type":"Explore","last_assistant_message":"done"}`},
	{Target: copilotsub.Target(), Payload: `{"hook_event_name":"SubagentStop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","agent_name":"explore","stop_reason":"end_turn","last_assistant_message":"done"}`},
	{Target: copilotstop.Target(), Payload: `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","agent_name":"explore","stop_reason":"end_turn"}`},
	{Target: cursorsub.Target(), Payload: `{"hook_event_name":"subagentStop","conversation_id":"c1","subagent_id":"a1","subagent_type":"explore","status":"completed","summary":"done"}`},
}

func hookReturning(res *subagentstop.Result) module.Hook {
	return newHook(func(context.Context, module.Env, subagentstop.Event) (*subagentstop.Result, error) {
		return res, nil
	})
}

func TestHook_Targets(t *testing.T) {
	hooktest.RequireTargets(t, newHook(nil), "claude/SubagentStop", "copilot/SubagentStop", "copilot/Stop", "cursor/subagentStop")
}

func TestHook_Contract(t *testing.T) {
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return newHook(nil)
		}
		return newHook(func(_ context.Context, _ module.Env, e subagentstop.Event) (*subagentstop.Result, error) {
			return nil, run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		})
	})
}

func TestHook_RunEvent(t *testing.T) {
	// The JSON of the Event that Run receives, by "agent/event".
	wantEvents := map[string]string{
		"claude/SubagentStop":  `{"Agent":"claude","Name":"SubagentStop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":"done"},"Subagent":{"ID":"a1","Type":"Explore","Task":"","Summary":"done","Status":"","TranscriptPath":"","LoopCount":0}}`,
		"copilot/SubagentStop": `{"Agent":"copilot","Name":"SubagentStop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"end_turn","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":"done"},"Subagent":{"ID":"","Type":"explore","Task":"","Summary":"done","Status":"end_turn","TranscriptPath":"","LoopCount":0}}`,
		"copilot/Stop":         `{"Agent":"copilot","Name":"Stop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"end_turn","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":""},"Subagent":{"ID":"","Type":"explore","Task":"","Summary":"","Status":"end_turn","TranscriptPath":"","LoopCount":0}}`,
		"cursor/subagentStop":  `{"Agent":"cursor","Name":"subagentStop","Session":"c1","Cwd":"","TranscriptPath":"","Turn":null,"Subagent":{"ID":"a1","Type":"explore","Task":"","Summary":"done","Status":"completed","TranscriptPath":"","LoopCount":0}}`,
	}
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			var got subagentstop.Event
			hooktest.Invoke(t, newHook(func(_ context.Context, _ module.Env, e subagentstop.Event) (*subagentstop.Result, error) {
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
		res  *subagentstop.Result
	}{
		{"follow up", subagentstop.FollowUp("run the tests")},
	}
	// The response each result produces for each case, by "result/agent/event".
	wantResponses := map[string]hooktest.Response{
		"follow up/claude/SubagentStop":  {Stdout: `{"decision":"block","reason":"run the tests"}`},
		"follow up/copilot/SubagentStop": {Stdout: `{"decision":"block","reason":"run the tests"}`},
		"follow up/copilot/Stop":         {Stdout: `{"decision":"block","reason":"run the tests"}`},
		"follow up/cursor/subagentStop":  {Stdout: `{"followup_message":"run the tests"}`},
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
	h := newHook(func(context.Context, module.Env, subagentstop.Event) (*subagentstop.Result, error) {
		called = true
		return subagentstop.FollowUp("run the tests"), nil
	})
	if got := hooktest.Invoke(t, h, c); got != (hooktest.Response{}) {
		t.Fatalf("response = %+v, want none", got)
	}
	if called {
		t.Fatal("Run was called for a Stop of the main agent")
	}
}

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run subagentstop.Run) module.Hook {
	mods := module.Resolve([]module.Module{{Name: "t", Hooks: []module.Hook{subagentstop.Hook{Run: run}}}},
		claudeportable.Manifest(), copilotportable.Manifest(), cursorportable.Manifest())
	return mods[0].Hooks[0]
}
