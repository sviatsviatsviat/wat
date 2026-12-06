package posttoolfailure_test

import (
	"context"
	"testing"

	claudefail "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/posttoolusefailure"
	copilotfail "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/posttoolusefailure"
	cursorfail "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/portable/posttoolfailure"
)

var cases = []hooktest.Case{
	{Target: claudefail.Target(), Payload: `{"hook_event_name":"PostToolUseFailure","session_id":"s1","tool_name":"Bash","tool_input":{"command":"ls"},"tool_use_id":"t1","error":"boom"}`},
	{Target: copilotfail.Target(), Payload: `{"hook_event_name":"PostToolUseFailure","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"bash","tool_input":{"command":"ls"},"error":"boom"}`},
	{Target: cursorfail.Target(), Payload: `{"hook_event_name":"postToolUseFailure","conversation_id":"c1","tool_name":"Shell","tool_input":{"command":"ls"},"tool_use_id":"t1","error_message":"boom"}`},
}

func hookReturning(res *posttoolfailure.Result) module.Hook {
	return newHook(func(context.Context, module.Env, posttoolfailure.Event) (*posttoolfailure.Result, error) {
		return res, nil
	})
}

func TestHook_Targets(t *testing.T) {
	hooktest.RequireTargets(t, newHook(nil), "claude/PostToolUseFailure", "copilot/PostToolUseFailure", "cursor/postToolUseFailure")
}

func TestHook_Contract(t *testing.T) {
	hooktest.CheckContract(t, cases, hooktest.ObserveResult(newHook), func(e posttoolfailure.Event) hooktest.Observed {
		return hooktest.Observed{Agent: e.Agent, Name: e.Name}
	})
}

func TestHook_RunEvent(t *testing.T) {
	// The JSON of the Event that Run receives, by "agent/event".
	wantEvents := map[string]string{
		"claude/PostToolUseFailure":  `{"Agent":"claude","Name":"PostToolUseFailure","Session":"s1","Cwd":"","TranscriptPath":"","Tool":{"Name":"bash","Native":"Bash","Input":{},"ID":"t1","Shell":"ls","MCP":false},"Result":{"Text":"","Raw":null,"Error":"boom","FailureType":"","DurationMs":0,"IsInterrupt":false}}`,
		"copilot/PostToolUseFailure": `{"Agent":"copilot","Name":"PostToolUseFailure","Session":"s1","Cwd":"","TranscriptPath":"","Tool":{"Name":"bash","Native":"bash","Input":{},"ID":"","Shell":"ls","MCP":false},"Result":{"Text":"","Raw":null,"Error":"boom","FailureType":"","DurationMs":0,"IsInterrupt":false}}`,
		"cursor/postToolUseFailure":  `{"Agent":"cursor","Name":"postToolUseFailure","Session":"c1","Cwd":"","TranscriptPath":"","Tool":{"Name":"bash","Native":"Shell","Input":{},"ID":"t1","Shell":"ls","MCP":false},"Result":{"Text":"","Raw":null,"Error":"boom","FailureType":"","DurationMs":0,"IsInterrupt":false}}`,
	}
	hooktest.CheckEvents(t, cases, hooktest.ObserveResult(newHook), wantEvents)
}

func TestHook_InvokeOutput(t *testing.T) {
	tests := []hooktest.OutputCase[*posttoolfailure.Result]{
		{Name: "claude context", Result: posttoolfailure.Context("retry with -f"), Case: cases[0], Want: hooktest.Response{Stdout: `{"hookSpecificOutput":{"additionalContext":"retry with -f","hookEventName":"PostToolUseFailure"}}`}},
		{Name: "copilot context", Result: posttoolfailure.Context("retry with -f"), Case: cases[1], Want: hooktest.Response{Stdout: `retry with -f`, Exit: 2}},
		{Name: "cursor discards the result", Result: posttoolfailure.Context("retry with -f"), Case: cases[2], Want: hooktest.Response{}},
	}
	hooktest.CheckOutputs(t, tests, hookReturning)
}

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run posttoolfailure.Run) module.Hook {
	return hooktest.Resolve(posttoolfailure.Hook{Run: run})
}
