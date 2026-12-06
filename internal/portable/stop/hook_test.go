package stop_test

import (
	"context"
	"testing"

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
	hooktest.CheckContract(t, cases, hooktest.ObserveResult(newHook), func(e stop.Event) hooktest.Observed {
		return hooktest.Observed{Agent: e.Agent, Name: e.Name}
	})
}

func TestHook_RunEvent(t *testing.T) {
	// The JSON of the Event that Run receives, by "agent/event".
	wantEvents := map[string]string{
		"claude/Stop":  `{"Agent":"claude","Name":"Stop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":"done"},"Subagent":null}`,
		"copilot/Stop": `{"Agent":"copilot","Name":"Stop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"end_turn","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":""},"Subagent":null}`,
		"cursor/stop":  `{"Agent":"cursor","Name":"stop","Session":"c1","Cwd":"","TranscriptPath":"","Turn":{"Status":"completed","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":""},"Subagent":null}`,
	}
	hooktest.CheckEvents(t, cases, hooktest.ObserveResult(newHook), wantEvents)
}

func TestHook_InvokeResults(t *testing.T) {
	results := []hooktest.ResultCase[*stop.Result]{
		{Name: "follow up", Result: stop.FollowUp("run the tests")},
	}
	// The response each result produces for each case, by "result/agent/event".
	wantResponses := map[string]hooktest.Response{
		"follow up/claude/Stop":  {Stdout: `{"decision":"block","reason":"run the tests"}`},
		"follow up/copilot/Stop": {Stdout: `{"decision":"block","reason":"run the tests"}`},
		"follow up/cursor/stop":  {Stdout: `{"followup_message":"run the tests"}`},
	}
	hooktest.CheckResults(t, cases, results, hookReturning, wantResponses)
}

func TestHook_IgnoresCopilotStopScopedToASubagent(t *testing.T) {
	c := hooktest.Case{Target: copilotstop.Target(), Payload: `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","agent_name":"explore","stop_reason":"end_turn"}`}
	hooktest.CheckIgnored(t, c, hooktest.ObserveResult(newHook))
}

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run stop.Run) module.Hook {
	return hooktest.Resolve(stop.Hook{Run: run})
}
