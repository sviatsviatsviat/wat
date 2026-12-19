package portablecopilot

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/copilot"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

const shellTool = "bash"

func TestMapPostToolUse(t *testing.T) {
	in := copilot.PostToolUseEvent{
		Envelope:   copilot.Envelope{SessionID: "s1", Cwd: "/w", TranscriptPath: transcript},
		ToolFields: copilot.ToolFields{ToolName: shellTool},
	}
	if err := in.BindToolInput([]byte(`{"tool_input":{"command":"ls"}}`)); err != nil {
		t.Fatal(err)
	}

	got := mapPostToolUse(in)

	want := portable.Envelope{Agent: agentCopilot, Name: "PostToolUse", Session: "s1", Cwd: "/w", TranscriptPath: transcript}
	if got.Envelope != want {
		t.Fatalf("envelope = %+v, want %+v", got.Envelope, want)
	}
	if tool := got.Tool; tool.Name != portable.ToolBash || tool.Native != shellTool || tool.Shell != "ls" {
		t.Fatalf("tool = %+v", tool)
	}
}

func TestPostToolUseOutput(t *testing.T) {
	got, err := postToolUseOutput(portable.Inform("look"))
	if err != nil || got.Reason() != "look" {
		t.Fatalf("postToolUseOutput = %+v, %v, want the reason look", got, err)
	}
}
