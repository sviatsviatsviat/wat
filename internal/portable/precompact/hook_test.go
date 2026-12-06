package precompact_test

import (
	"testing"

	claudecompact "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/compact/precompact"
	copilotcompact "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/compact/precompact"
	cursorcompact "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/compact/precompact"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/portable/precompact"
)

var cases = []hooktest.Case{
	{Target: claudecompact.Target(), Payload: `{"hook_event_name":"PreCompact","session_id":"s1","trigger":"auto"}`},
	{Target: copilotcompact.Target(), Payload: `{"hook_event_name":"PreCompact","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","trigger":"auto"}`},
	{Target: cursorcompact.Target(), Payload: `{"hook_event_name":"preCompact","conversation_id":"c1","trigger":"auto"}`},
}

func TestHook_Targets(t *testing.T) {
	hooktest.RequireTargets(t, newHook(nil), "claude/PreCompact", "copilot/PreCompact", "cursor/preCompact")
}

func TestHook_Contract(t *testing.T) {
	hooktest.CheckContract(t, cases, hooktest.Observe(newHook), func(e precompact.Event) hooktest.Observed {
		return hooktest.Observed{Agent: e.Agent, Name: e.Name}
	})
}

func TestHook_RunEvent(t *testing.T) {
	// The JSON of the Event that Run receives, by "agent/event".
	wantEvents := map[string]string{
		"claude/PreCompact":  `{"Agent":"claude","Name":"PreCompact","Session":"s1","Cwd":"","TranscriptPath":"","Compact":{"Trigger":"auto","CustomInstructions":""}}`,
		"copilot/PreCompact": `{"Agent":"copilot","Name":"PreCompact","Session":"s1","Cwd":"","TranscriptPath":"","Compact":{"Trigger":"auto","CustomInstructions":""}}`,
		"cursor/preCompact":  `{"Agent":"cursor","Name":"preCompact","Session":"c1","Cwd":"","TranscriptPath":"","Compact":{"Trigger":"auto","CustomInstructions":""}}`,
	}
	hooktest.CheckEvents(t, cases, hooktest.Observe(newHook), wantEvents)
}

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run precompact.Run) module.Hook {
	return hooktest.Resolve(precompact.Hook{Run: run})
}
