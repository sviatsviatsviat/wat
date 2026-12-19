package portableclaude

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/claude"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func TestMapPostToolUse(t *testing.T) {
	in := claude.PostToolUseEvent{
		Envelope:   claude.Envelope{SessionID: "s1", Cwd: "/w", TranscriptPath: transcript},
		ToolFields: claude.ToolFields{ToolName: "Read", ToolUseID: "t1"},
	}
	if err := in.BindToolInput([]byte(`{"tool_input":{"file_path":"a.go"}}`)); err != nil {
		t.Fatal(err)
	}

	got := mapPostToolUse(in)

	want := &portable.PostToolEvent{
		Envelope: portable.Envelope{Agent: agentClaude, Name: "PostToolUse", Session: "s1", Cwd: "/w", TranscriptPath: transcript},
		Tool:     portable.NewToolCall("Read", []byte(`{"file_path":"a.go"}`), "t1"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("event = %+v, tool = %+v, want %+v", got, got.Tool, want)
	}
}

func TestPostToolUseOutput(t *testing.T) {
	got, err := postToolUseOutput(portable.Inform("look"))

	if want := claude.PostToolUse.Output("look"); !reflect.DeepEqual(got, want) || err != nil {
		t.Fatalf("postToolUseOutput = %+v, %v, want %+v", got, err, want)
	}
}
