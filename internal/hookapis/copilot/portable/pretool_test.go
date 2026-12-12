package portable_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/pretooluse"
	copilotportable "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	editOldNewPayload   = `{"hook_event_name":"PreToolUse","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"edit","tool_input":{"path":"a.go","old_str":"x","new_str":"y"}}`
	editFileTextPayload = `{"hook_event_name":"PreToolUse","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"str_replace_editor","tool_input":{"file_path":"a.go","file_text":"package a"}}`
)

func TestMapPreToolUse_EditFields(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    tools.EditInput
		native  string
	}{
		{name: "old_str and new_str", payload: editOldNewPayload, native: "edit", want: tools.EditInput{Path: "a.go", OldString: "x", NewString: "y"}},
		{name: "file_text", payload: editFileTextPayload, native: "str_replace_editor", want: tools.EditInput{Path: "a.go", Content: "package a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			native := hooktest.Decode[pretooluse.Event](t, pretooluse.Event{}.Target(), tt.payload)
			ev := copilotportable.MapPreToolUse(native)
			if ev.Tool.Name != tools.ToolEdit || ev.Tool.Native != tt.native {
				t.Fatalf("Tool name = %q, native = %q", ev.Tool.Name, ev.Tool.Native)
			}
			got, ok := ev.Tool.Input.AsEdit()
			if !ok || got != tt.want {
				t.Fatalf("AsEdit() = %+v, %v, want %+v", got, ok, tt.want)
			}
		})
	}
}
