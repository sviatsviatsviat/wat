package portableclaude

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"

	"github.com/sviatsviatsviat/wat/internal/agents/claude"
)

const (
	agentClaude = "claude"
	transcript  = "/t.jsonl"
	lastMessage = "done"
)

func TestMapPreToolUse(t *testing.T) {
	in := claude.PreToolUseEvent{
		Envelope:   claude.Envelope{SessionID: "s1", Cwd: "/w", TranscriptPath: transcript},
		ToolFields: claude.ToolFields{ToolName: "Bash", ToolUseID: "t1"},
	}
	if err := in.BindToolInput([]byte(`{"tool_input":{"command":"ls"}}`)); err != nil {
		t.Fatal(err)
	}

	got := mapPreToolUse(in)

	want := portable.Envelope{Agent: agentClaude, Name: "PreToolUse", Session: "s1", Cwd: "/w", TranscriptPath: transcript}
	if got.Envelope != want {
		t.Fatalf("envelope = %+v, want %+v", got.Envelope, want)
	}
	if tool := got.Tool; tool.Name != portable.ToolBash || tool.Native != "Bash" || tool.ID != "t1" || tool.Shell != "ls" || tool.MCP {
		t.Fatalf("tool = %+v", tool)
	}
}
