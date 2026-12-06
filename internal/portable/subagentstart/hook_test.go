package subagentstart_test

import (
	"context"
	"testing"

	claudeportable "github.com/sviatsviatsviat/wat/internal/agent/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/agent/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/agent/cursor/portable"

	claudesub "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/agent/subagentstart"
	copilotsub "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/subagentstart"
	cursorsub "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/portable/subagentstart"
)

var cases = []hooktest.Case{
	{Target: claudesub.Target(), Payload: `{"hook_event_name":"SubagentStart","session_id":"s1","agent_id":"a1","agent_type":"Explore"}`},
	{Target: copilotsub.Target(), Payload: `{"hook_event_name":"SubagentStart","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","agent_name":"explore"}`},
	{Target: cursorsub.Target(), Payload: `{"hook_event_name":"subagentStart","conversation_id":"c1","subagent_id":"a1","subagent_type":"explore","task":"look"}`},
}

func TestHook_Targets(t *testing.T) {
	hooktest.RequireTargets(t, newHook(nil), "claude/SubagentStart", "copilot/SubagentStart", "cursor/subagentStart")
}

func TestHook_Contract(t *testing.T) {
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return newHook(nil)
		}
		return newHook(func(_ context.Context, _ module.Env, e subagentstart.Event) error {
			return run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		})
	})
}

func TestHook_RunEvent(t *testing.T) {
	// The JSON of the Event that Run receives, by "agent/event".
	wantEvents := map[string]string{
		"claude/SubagentStart":  `{"Agent":"claude","Name":"SubagentStart","Session":"s1","Cwd":"","TranscriptPath":"","Subagent":{"ID":"a1","Type":"Explore","Task":"","Summary":"","Status":"","TranscriptPath":"","LoopCount":0}}`,
		"copilot/SubagentStart": `{"Agent":"copilot","Name":"SubagentStart","Session":"s1","Cwd":"","TranscriptPath":"","Subagent":{"ID":"","Type":"explore","Task":"","Summary":"","Status":"","TranscriptPath":"","LoopCount":0}}`,
		"cursor/subagentStart":  `{"Agent":"cursor","Name":"subagentStart","Session":"c1","Cwd":"","TranscriptPath":"","Subagent":{"ID":"a1","Type":"explore","Task":"look","Summary":"","Status":"","TranscriptPath":"","LoopCount":0}}`,
	}
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			var got subagentstart.Event
			hooktest.Invoke(t, newHook(func(_ context.Context, _ module.Env, e subagentstart.Event) error {
				got = e
				return nil
			}), c)
			hooktest.RequireEvent(t, got, wantEvents[c.Name()])
		})
	}
}

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run subagentstart.Run) module.Hook {
	mods := module.Resolve([]module.Module{{Name: "t", Hooks: []module.Hook{subagentstart.Hook{Run: run}}}},
		claudeportable.Manifest(), copilotportable.Manifest(), cursorportable.Manifest())
	return mods[0].Hooks[0]
}
