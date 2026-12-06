package userprompt_test

import (
	"testing"

	claudeprompt "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/prompt/userpromptsubmit"
	copilotprompt "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/prompt/userpromptsubmitted"
	cursorprompt "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/prompt/beforesubmitprompt"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/portable/userprompt"
)

var cases = []hooktest.Case{
	{Target: claudeprompt.Target(), Payload: `{"hook_event_name":"UserPromptSubmit","session_id":"s1","prompt":"hi"}`},
	{Target: copilotprompt.Target(), Payload: `{"hook_event_name":"UserPromptSubmit","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","prompt":"hi"}`},
	{Target: cursorprompt.Target(), Payload: `{"hook_event_name":"beforeSubmitPrompt","conversation_id":"c1","prompt":"hi"}`},
}

func TestHook_Targets(t *testing.T) {
	hooktest.RequireTargets(t, newHook(nil), "claude/UserPromptSubmit", "copilot/UserPromptSubmit", "cursor/beforeSubmitPrompt")
}

func TestHook_Contract(t *testing.T) {
	hooktest.CheckContract(t, cases, hooktest.Observe(newHook), func(e userprompt.Event) hooktest.Observed {
		return hooktest.Observed{Agent: e.Agent, Name: e.Name}
	})
}

func TestHook_RunEvent(t *testing.T) {
	// The JSON of the Event that Run receives, by "agent/event".
	wantEvents := map[string]string{
		"claude/UserPromptSubmit":   `{"Agent":"claude","Name":"UserPromptSubmit","Session":"s1","Cwd":"","TranscriptPath":"","Prompt":"hi"}`,
		"copilot/UserPromptSubmit":  `{"Agent":"copilot","Name":"UserPromptSubmit","Session":"s1","Cwd":"","TranscriptPath":"","Prompt":"hi"}`,
		"cursor/beforeSubmitPrompt": `{"Agent":"cursor","Name":"beforeSubmitPrompt","Session":"c1","Cwd":"","TranscriptPath":"","Prompt":"hi"}`,
	}
	hooktest.CheckEvents(t, cases, hooktest.Observe(newHook), wantEvents)
}

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run userprompt.Run) module.Hook {
	return hooktest.Resolve(userprompt.Hook{Run: run})
}
