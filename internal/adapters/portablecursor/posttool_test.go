package portablecursor

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/cursor"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

const (
	shellTool      = "Shell"
	postTranscript = "/t.jsonl"
	message        = "look"
)

func TestMapPostToolUse(t *testing.T) {
	path := postTranscript
	in := cursor.PostToolUseEvent{
		Envelope:   cursor.Envelope{ConversationID: "c1", Cwd: "/w", TranscriptPath: &path},
		ToolFields: cursor.ToolFields{ToolName: shellTool, ToolUseID: "t1"},
	}
	if err := in.BindToolInput([]byte(`{"tool_input":{"command":"ls"}}`)); err != nil {
		t.Fatal(err)
	}

	got := mapPostToolUse(in)

	if got.Agent != agentCursor || got.Name != "postToolUse" || got.Session != "c1" || got.Cwd != "/w" || got.TranscriptPath != path {
		t.Fatalf("envelope = %+v", got.Envelope)
	}
	if got.Tool.Name != portable.ToolBash || got.Tool.Native != shellTool || got.Tool.ID != "t1" || got.Tool.Shell != "ls" {
		t.Fatalf("tool = %+v", got.Tool)
	}
}

func TestPostToolUseOutput(t *testing.T) {
	got, err := postToolUseOutput(portable.Inform(message))

	if err != nil || got.Reason() != message {
		t.Fatalf("postToolUseOutput = %+v, %v, want the reason %q", got, err, message)
	}
}
