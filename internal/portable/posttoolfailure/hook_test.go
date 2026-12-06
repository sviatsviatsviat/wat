package posttoolfailure_test

import (
	"context"
	"testing"

	claudeportable "github.com/sviatsviatsviat/wat/internal/agent/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/agent/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/agent/cursor/portable"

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
	hooktest.Contract(t, cases, func(run func(hooktest.Observed) error) module.Hook {
		if run == nil {
			return newHook(nil)
		}
		return newHook(func(_ context.Context, _ module.Env, e posttoolfailure.Event) (*posttoolfailure.Result, error) {
			return nil, run(hooktest.Observed{Agent: e.Agent, Name: e.Name})
		})
	})
}

func TestHook_RunEvent(t *testing.T) {
	// The JSON of the Event that Run receives, by "agent/event".
	wantEvents := map[string]string{
		"claude/PostToolUseFailure":  `{"Agent":"claude","Name":"PostToolUseFailure","Session":"s1","Cwd":"","TranscriptPath":"","Tool":{"Name":"bash","Native":"Bash","Input":{},"ID":"t1","Shell":"ls","MCP":false},"Result":{"Text":"","Raw":null,"Error":"boom","FailureType":"","DurationMs":0,"IsInterrupt":false}}`,
		"copilot/PostToolUseFailure": `{"Agent":"copilot","Name":"PostToolUseFailure","Session":"s1","Cwd":"","TranscriptPath":"","Tool":{"Name":"bash","Native":"bash","Input":{},"ID":"","Shell":"ls","MCP":false},"Result":{"Text":"","Raw":null,"Error":"boom","FailureType":"","DurationMs":0,"IsInterrupt":false}}`,
		"cursor/postToolUseFailure":  `{"Agent":"cursor","Name":"postToolUseFailure","Session":"c1","Cwd":"","TranscriptPath":"","Tool":{"Name":"bash","Native":"Shell","Input":{},"ID":"t1","Shell":"ls","MCP":false},"Result":{"Text":"","Raw":null,"Error":"boom","FailureType":"","DurationMs":0,"IsInterrupt":false}}`,
	}
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			var got posttoolfailure.Event
			hooktest.Invoke(t, newHook(func(_ context.Context, _ module.Env, e posttoolfailure.Event) (*posttoolfailure.Result, error) {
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
		res  *posttoolfailure.Result
	}{
		{"context", posttoolfailure.Context("retry with -f")},
	}
	// The response each result produces for each case, by "result/agent/event".
	wantResponses := map[string]hooktest.Response{
		"context/claude/PostToolUseFailure":  {Stdout: `{"hookSpecificOutput":{"additionalContext":"retry with -f","hookEventName":"PostToolUseFailure"}}`},
		"context/copilot/PostToolUseFailure": {Stdout: `retry with -f`, Exit: 2},
		"context/cursor/postToolUseFailure":  {},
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
		res    *posttoolfailure.Result
		target int // index into cases
		want   hooktest.Response
	}{
		{"claude context", posttoolfailure.Context("retry with -f"), 0, hooktest.Response{Stdout: `{"hookSpecificOutput":{"additionalContext":"retry with -f","hookEventName":"PostToolUseFailure"}}`}},
		{"copilot context", posttoolfailure.Context("retry with -f"), 1, hooktest.Response{Stdout: `retry with -f`, Exit: 2}},
		{"cursor discards the result", posttoolfailure.Context("retry with -f"), 2, hooktest.Response{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hooktest.Invoke(t, hookReturning(tt.res), cases[tt.target]); got != tt.want {
				t.Fatalf("response = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run posttoolfailure.Run) module.Hook {
	mods := module.Resolve([]module.Module{{Name: "t", Hooks: []module.Hook{posttoolfailure.Hook{Run: run}}}},
		claudeportable.Manifest(), copilotportable.Manifest(), cursorportable.Manifest())
	return mods[0].Hooks[0]
}
