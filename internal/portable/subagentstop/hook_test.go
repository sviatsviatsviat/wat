package subagentstop_test

import (
	"context"
	"testing"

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
	hooktest.CheckContract(t, cases, hooktest.ObserveResult(newHook), func(e subagentstop.Event) hooktest.Observed {
		return hooktest.Observed{Agent: e.Agent, Name: e.Name}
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
	hooktest.CheckEvents(t, cases, hooktest.ObserveResult(newHook), wantEvents)
}

func TestHook_InvokeResults(t *testing.T) {
	results := []hooktest.ResultCase[*subagentstop.Result]{
		{Name: "follow up", Result: subagentstop.FollowUp("run the tests")},
	}
	// The response each result produces for each case, by "result/agent/event".
	wantResponses := map[string]hooktest.Response{
		"follow up/claude/SubagentStop":  {Stdout: `{"decision":"block","reason":"run the tests"}`},
		"follow up/copilot/SubagentStop": {Stdout: `{"decision":"block","reason":"run the tests"}`},
		"follow up/copilot/Stop":         {Stdout: `{"decision":"block","reason":"run the tests"}`},
		"follow up/cursor/subagentStop":  {Stdout: `{"followup_message":"run the tests"}`},
	}
	hooktest.CheckResults(t, cases, results, hookReturning, wantResponses)
}

func TestHook_IgnoresCopilotStopOfTheMainAgent(t *testing.T) {
	c := hooktest.Case{Target: copilotstop.Target(), Payload: `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","stop_reason":"end_turn"}`}
	hooktest.CheckIgnored(t, c, hooktest.ObserveResult(newHook))
}

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run subagentstop.Run) module.Hook {
	return hooktest.Resolve(subagentstop.Hook{Run: run})
}
