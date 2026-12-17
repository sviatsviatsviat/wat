package portablecursor

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforemcpexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforereadfile"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforeshellexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portablepretool "github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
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
			in := pretooluse.Event{
				Envelope:   event.Envelope{ConversationID: "c1", Cwd: "/w", TranscriptPath: &path},
				ToolFields: event.ToolFields{ToolName: tt.native, ToolUseID: "t1"},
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
	got := mapBeforeShellExecution(beforeshellexecution.Event{
		Envelope: event.Envelope{ConversationID: "c1", Cwd: "/w"},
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
	in := beforemcpexecution.Event{
		Envelope:   event.Envelope{ConversationID: "c1", Cwd: "/w"},
		ToolFields: event.ToolFields{ToolName: mcpTool},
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
	got := mapBeforeReadFile(beforereadfile.Event{Envelope: event.Envelope{ConversationID: "c1"}})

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
	responder := event.PermissionResponder()
	asked, askExit, askErr := responder.Encode(ask)
	denied, denyExit, denyErr := responder.Encode(deny)
	if err := errors.Join(askErr, denyErr); err != nil || askExit != 0 || denyExit != 0 {
		t.Fatalf("Encode = %v, exits %d and %d", err, askExit, denyExit)
	}
	if string(asked) != `{"agent_message":"sure?","permission":"ask"}` || string(denied) != `{"permission":"deny","user_message":"sure?"}` {
		t.Fatalf("verdicts = %s and %s, want an ask and a denial with the reason", asked, denied)
	}
}

func TestPreTool(t *testing.T) {
	var got []string
	for _, h := range preTool(common.Hook{}) {
		got = append(got, fmt.Sprintf("%s/%s", h.Target.Agent, h.Target.Event))
	}
	want := []string{"cursor/preToolUse", "cursor/beforeShellExecution", "cursor/beforeMCPExecution", "cursor/beforeReadFile"}
	if !slices.Equal(got, want) {
		t.Fatalf("Targets = %v, want %v", got, want)
	}
}
