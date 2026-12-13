package portable

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
)

func TestToolCall(t *testing.T) {
	tests := []struct {
		native, raw, name string
		edit              tools.EditInput
	}{
		{native: "edit", raw: `{"tool_input":{"path":"a.go","old_str":"x","new_str":"y"}}`, name: tools.ToolEdit, edit: tools.EditInput{Path: "a.go", OldString: "x", NewString: "y"}},
		{native: "str_replace_editor", raw: `{"tool_input":{"file_path":"a.go","file_text":"package a"}}`, name: tools.ToolEdit, edit: tools.EditInput{Path: "a.go", Content: "package a"}},
		{native: "bash", raw: `{"tool_input":{"command":"ls"}}`, name: tools.ToolBash},
	}
	for _, tt := range tests {
		t.Run(tt.native, func(t *testing.T) {
			fields := event.ToolFields{ToolName: tt.native}
			if err := fields.BindToolInput([]byte(tt.raw)); err != nil {
				t.Fatal(err)
			}

			call := toolCall(fields.NativeToolName(), fields.Input())

			if call.Name != tt.name || call.Native != tt.native {
				t.Fatalf("Tool name = %q, native = %q", call.Name, call.Native)
			}
			if got, _ := call.Input.AsEdit(); got != tt.edit {
				t.Fatalf("AsEdit() = %+v, want %+v", got, tt.edit)
			}
		})
	}
}
