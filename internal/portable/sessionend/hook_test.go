package sessionend_test

import (
	"context"
	"testing"

	claudeportable "github.com/sviatsviatsviat/wat/internal/agent/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/agent/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/agent/cursor/portable"

	claudeend "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/session/sessionend"
	copilotend "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/session/sessionend"
	cursorend "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/session/sessionend"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/portable/sessionend"
)

var cases = []hooktest.Case{
	{Target: claudeend.Target(), Payload: `{"hook_event_name":"SessionEnd","session_id":"s1","reason":"clear"}`},
	{Target: copilotend.Target(), Payload: `{"hook_event_name":"SessionEnd","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","reason":"complete"}`},
	{Target: cursorend.Target(), Payload: `{"hook_event_name":"sessionEnd","conversation_id":"c1","reason":"completed"}`},
}

func TestHook_Targets(t *testing.T) {
	hooktest.RequireTargets(t, newHook(nil), "claude/SessionEnd", "copilot/SessionEnd", "cursor/sessionEnd")
}

func TestHook_Contract(t *testing.T) {
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return newHook(nil)
		}
		return newHook(func(_ context.Context, _ module.Env, e sessionend.Event) error {
			return run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		})
	})
}

func TestHook_RunEvent(t *testing.T) {
	// The JSON of the Event that Run receives, by "agent/event".
	wantEvents := map[string]string{
		"claude/SessionEnd":  `{"Agent":"claude","Name":"SessionEnd","Session":"s1","Cwd":"","TranscriptPath":"","Life":{"Source":"","Reason":"clear","Model":"","InitialPrompt":"","Background":false}}`,
		"copilot/SessionEnd": `{"Agent":"copilot","Name":"SessionEnd","Session":"s1","Cwd":"","TranscriptPath":"","Life":{"Source":"","Reason":"complete","Model":"","InitialPrompt":"","Background":false}}`,
		"cursor/sessionEnd":  `{"Agent":"cursor","Name":"sessionEnd","Session":"c1","Cwd":"","TranscriptPath":"","Life":{"Source":"","Reason":"completed","Model":"","InitialPrompt":"","Background":false}}`,
	}
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			var got sessionend.Event
			hooktest.Invoke(t, newHook(func(_ context.Context, _ module.Env, e sessionend.Event) error {
				got = e
				return nil
			}), c)
			hooktest.RequireEvent(t, got, wantEvents[c.Name()])
		})
	}
}

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run sessionend.Run) module.Hook {
	mods := module.Resolve([]module.Module{{Name: "t", Hooks: []module.Hook{sessionend.Hook{Run: run}}}},
		claudeportable.Manifest(), copilotportable.Manifest(), cursorportable.Manifest())
	return mods[0].Hooks[0]
}
