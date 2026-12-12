package portable_test

import (
	"testing"

	copilotportable "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/portable"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestManifest(t *testing.T) {
	hooktest.CheckAgentManifest(t, "copilot", copilotportable.Manifest())
}

const (
	blockRunTestsOutput = `{"decision":"block","reason":"run the tests"}`
)

const (
	followUpPrompt = "follow up"
)

func TestPortableHooks(t *testing.T) {
	hooktest.CheckHooks(t, copilotportable.Manifest(),
		hooktest.HookCase{Hook: "pretool", Native: "PreToolUse", Payload: `{"hook_event_name":"PreToolUse","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"bash","tool_input":{"command":"ls"}}`, Responses: map[string]hooktest.Response{"ask": {Stdout: `{"permission_decision":"ask","permission_decision_reason":"sure?"}`}}},
		hooktest.HookCase{Hook: "stop", Native: "Stop", Payload: `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","stop_reason":"end_turn"}`, Event: `{"Agent":"copilot","Name":"Stop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"end_turn","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":""},"Subagent":null}`, Responses: map[string]hooktest.Response{followUpPrompt: {Stdout: blockRunTestsOutput}}},
		hooktest.HookCase{Hook: "subagentstop", Native: "SubagentStop", Payload: `{"hook_event_name":"SubagentStop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","agent_name":"explore","stop_reason":"end_turn","last_assistant_message":"done"}`, Event: `{"Agent":"copilot","Name":"SubagentStop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"end_turn","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":"done"},"Subagent":{"ID":"","Type":"explore","Task":"","Summary":"done","Status":"end_turn","TranscriptPath":"","LoopCount":0}}`, Responses: map[string]hooktest.Response{followUpPrompt: {Stdout: blockRunTestsOutput}}},
		hooktest.HookCase{Hook: "subagentstop", Native: "Stop", Payload: `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","agent_name":"explore","stop_reason":"end_turn"}`, Event: `{"Agent":"copilot","Name":"Stop","Session":"s1","Cwd":"","TranscriptPath":"","Turn":{"Status":"end_turn","LoopCount":0,"StopHookActive":false,"LastAssistantMessage":""},"Subagent":{"ID":"","Type":"explore","Task":"","Summary":"","Status":"end_turn","TranscriptPath":"","LoopCount":0}}`, Responses: map[string]hooktest.Response{followUpPrompt: {Stdout: blockRunTestsOutput}}},
	)
}

func TestPortableHooks_IgnoresCopilotStopScopedToASubagent(t *testing.T) {
	hooktest.CheckIgnored(t, copilotportable.Manifest(), "stop", "Stop", `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","agent_name":"explore","stop_reason":"end_turn"}`)
}

func TestPortableHooks_IgnoresCopilotStopOfTheMainAgent(t *testing.T) {
	hooktest.CheckIgnored(t, copilotportable.Manifest(), "subagentstop", "Stop", `{"hook_event_name":"Stop","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","stop_reason":"end_turn"}`)
}
