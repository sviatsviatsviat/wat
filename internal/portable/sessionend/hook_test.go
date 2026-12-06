package sessionend_test

import (
	"testing"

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
	hooktest.CheckContract(t, cases, hooktest.Observe(newHook), func(e sessionend.Event) hooktest.Observed {
		return hooktest.Observed{Agent: e.Agent, Name: e.Name}
	})
}

func TestHook_RunEvent(t *testing.T) {
	// The JSON of the Event that Run receives, by "agent/event".
	wantEvents := map[string]string{
		"claude/SessionEnd":  `{"Agent":"claude","Name":"SessionEnd","Session":"s1","Cwd":"","TranscriptPath":"","Life":{"Source":"","Reason":"clear","Model":"","InitialPrompt":"","Background":false}}`,
		"copilot/SessionEnd": `{"Agent":"copilot","Name":"SessionEnd","Session":"s1","Cwd":"","TranscriptPath":"","Life":{"Source":"","Reason":"complete","Model":"","InitialPrompt":"","Background":false}}`,
		"cursor/sessionEnd":  `{"Agent":"cursor","Name":"sessionEnd","Session":"c1","Cwd":"","TranscriptPath":"","Life":{"Source":"","Reason":"completed","Model":"","InitialPrompt":"","Background":false}}`,
	}
	hooktest.CheckEvents(t, cases, hooktest.Observe(newHook), wantEvents)
}

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run sessionend.Run) module.Hook {
	return hooktest.Resolve(sessionend.Hook{Run: run})
}
