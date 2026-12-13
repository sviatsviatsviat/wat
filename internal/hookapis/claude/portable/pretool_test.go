package portable

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
)

const (
	agentClaude = "claude"
	transcript  = "/t.jsonl"
	lastMessage = "done"
)

func TestMapPreToolUse(t *testing.T) {
	in := pretooluse.Event{
		Envelope:   event.Envelope{SessionID: "s1", Cwd: "/w", TranscriptPath: transcript},
		ToolFields: event.ToolFields{ToolName: "Bash", ToolUseID: "t1"},
	}
	if err := in.BindToolInput([]byte(`{"tool_input":{"command":"ls"}}`)); err != nil {
		t.Fatal(err)
	}

	got := mapPreToolUse(in)

	want := model.Envelope{Agent: agentClaude, Name: "PreToolUse", Session: "s1", Cwd: "/w", TranscriptPath: transcript}
	if got.Envelope != want {
		t.Fatalf("envelope = %+v, want %+v", got.Envelope, want)
	}
	if tool := got.Tool; tool.Name != tools.ToolBash || tool.Native != "Bash" || tool.ID != "t1" || tool.Shell != "ls" || tool.MCP {
		t.Fatalf("tool = %+v", tool)
	}
}
