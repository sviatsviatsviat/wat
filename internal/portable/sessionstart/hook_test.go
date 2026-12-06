package sessionstart_test

import (
	"context"
	"testing"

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
	hooktest.CheckContract(t, cases, hooktest.ObserveResult(newHook), func(e sessionstart.Event) hooktest.Observed {
		return hooktest.Observed{Agent: e.Agent, Name: e.Name}
	})
}

func TestHook_RunEvent(t *testing.T) {
	// The JSON of the Event that Run receives, by "agent/event".
	wantEvents := map[string]string{
		"claude/SessionStart":  `{"Agent":"claude","Name":"SessionStart","Session":"s1","Cwd":"","TranscriptPath":"","Life":{"Source":"startup","Reason":"","Model":"m","InitialPrompt":"","Background":false}}`,
		"copilot/SessionStart": `{"Agent":"copilot","Name":"SessionStart","Session":"s1","Cwd":"","TranscriptPath":"","Life":{"Source":"new","Reason":"","Model":"","InitialPrompt":"","Background":false}}`,
		"cursor/sessionStart":  `{"Agent":"cursor","Name":"sessionStart","Session":"c1","Cwd":"","TranscriptPath":"","Life":{"Source":"","Reason":"","Model":"m","InitialPrompt":"","Background":false}}`,
	}
	hooktest.CheckEvents(t, cases, hooktest.ObserveResult(newHook), wantEvents)
}

func TestHook_InvokeResults(t *testing.T) {
	results := []hooktest.ResultCase[*sessionstart.Result]{
		{Name: "context", Result: sessionstart.Context("be careful")},
		{Name: "empty context", Result: sessionstart.Context("")},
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
	hooktest.CheckResults(t, cases, results, hookReturning, wantResponses)
}

func TestHook_InvokeOutput(t *testing.T) {
	tests := []hooktest.OutputCase[*sessionstart.Result]{
		{Name: "claude context", Result: sessionstart.Context("be careful"), Case: cases[0], Want: hooktest.Response{Stdout: `{"hookSpecificOutput":{"additionalContext":"be careful","hookEventName":"SessionStart"}}`}},
		{Name: "copilot context", Result: sessionstart.Context("be careful"), Case: cases[1], Want: hooktest.Response{Stdout: `{"additional_context":"be careful"}`}},
		{Name: "cursor context", Result: sessionstart.Context("be careful"), Case: cases[2], Want: hooktest.Response{Stdout: `{"additional_context":"be careful"}`}},
	}
	hooktest.CheckOutputs(t, tests, hookReturning)
}

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run sessionstart.Run) module.Hook {
	return hooktest.Resolve(sessionstart.Hook{Run: run})
}
