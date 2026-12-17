package portablecursor

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/cursor"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/model"
	portablepretool "github.com/sviatsviatsviat/wat/internal/agents/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/tools"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

const (
	agentCursor = "cursor"
	mcpTool     = "mcp_tool"
)

func TestMapPreToolUse(t *testing.T) {
	tests := []struct{ native, raw, name, shell string }{
		{native: "Shell", raw: `{"tool_input":{"command":"ls"}}`, name: tools.ToolBash, shell: "ls"},
		{native: "Write", raw: `{"tool_input":{"file_path":"a.go"}}`, name: tools.ToolWrite},
	}
	for _, tt := range tests {
		t.Run(tt.native, func(t *testing.T) {
			path := "/t.jsonl"
			in := cursor.PreToolUseEvent{
				Envelope:   cursor.Envelope{ConversationID: "c1", Cwd: "/w", TranscriptPath: &path},
				ToolFields: cursor.ToolFields{ToolName: tt.native, ToolUseID: "t1"},
			}
			if err := in.BindToolInput([]byte(tt.raw)); err != nil {
				t.Fatal(err)
			}
			got := mapPreToolUse(in)
			if want := (model.Envelope{Agent: agentCursor, Name: "preToolUse", Session: "c1", Cwd: "/w", TranscriptPath: path}); got.Envelope != want {
				t.Fatalf("envelope = %+v, want %+v", got.Envelope, want)
			}
			tool := got.Tool
			if tool.Name != tt.name || tool.Native != tt.native || tool.ID != "t1" || tool.Shell != tt.shell {
				t.Fatalf("tool = %+v", tool)
			}
		})
	}
}

func TestMapBeforeShellExecution(t *testing.T) {
	got := mapBeforeShellExecution(cursor.BeforeShellExecutionEvent{
		Envelope: cursor.Envelope{ConversationID: "c1", Cwd: "/w"},
		Command:  "ls",
	})

	want := &portablepretool.Event{
		Envelope: model.Envelope{Agent: agentCursor, Name: "beforeShellExecution", Session: "c1", Cwd: "/w"},
		Tool:     &model.ToolCall{Name: tools.ToolBash, Native: "beforeShellExecution", Shell: "ls"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("event = %+v, tool = %+v, want %+v", got, got.Tool, want)
	}
}

func TestMapBeforeMCPExecution(t *testing.T) {
	in := cursor.BeforeMCPExecutionEvent{
		Envelope:   cursor.Envelope{ConversationID: "c1", Cwd: "/w"},
		ToolFields: cursor.ToolFields{ToolName: mcpTool},
	}
	if err := in.BindToolInput([]byte(`{"tool_input":{"a":1}}`)); err != nil {
		t.Fatal(err)
	}

	got := mapBeforeMCPExecution(in)

	want := model.Envelope{Agent: agentCursor, Name: "beforeMCPExecution", Session: "c1", Cwd: "/w"}
	if got.Envelope != want {
		t.Fatalf("envelope = %+v, want %+v", got.Envelope, want)
	}
	if tool := got.Tool; tool.Name != mcpTool || tool.Native != mcpTool || !tool.MCP || tool.Shell != "" {
		t.Fatalf("tool = %+v", tool)
	}
}

func TestMapBeforeReadFile(t *testing.T) {
	got := mapBeforeReadFile(cursor.BeforeReadFileEvent{Envelope: cursor.Envelope{ConversationID: "c1"}})

	want := &portablepretool.Event{
		Envelope: model.Envelope{Agent: agentCursor, Name: "beforeReadFile", Session: "c1"},
		Tool:     &model.ToolCall{Name: tools.ToolRead, Native: "beforeReadFile"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("event = %+v, tool = %+v, want %+v", got, got.Tool, want)
	}
}

func TestPreToolVerdicts(t *testing.T) {
	result := &portablepretool.Result{Reason: "sure?"}
	ask, askErr := cursorVerdict(result)
	deny, denyErr := beforeReadFileOutput(result)
	if err := errors.Join(askErr, denyErr); err != nil {
		t.Fatal(err)
	}
	if want := cursor.AskPermission("sure?"); !reflect.DeepEqual(ask, want) {
		t.Fatalf("verdict = %+v, want an ask with the reason for the agent", ask)
	}
	if want := cursor.DenyPermissionUserMessage("sure?"); !reflect.DeepEqual(deny, want) {
		t.Fatalf("read verdict = %+v, want a denial with the reason for the user", deny)
	}
}

func TestPreTool(t *testing.T) {
	var got []string
	for _, h := range preTool(hooks.Hook{}) {
		got = append(got, fmt.Sprintf("%s/%s", h.Target.Agent, h.Target.Event))
	}
	want := []string{"cursor/preToolUse", "cursor/beforeShellExecution", "cursor/beforeMCPExecution", "cursor/beforeReadFile"}
	if !slices.Equal(got, want) {
		t.Fatalf("Targets = %v, want %v", got, want)
	}
}
