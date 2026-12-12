package tools

import (
	"encoding/json"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func TestInput_AsEdit(t *testing.T) {
	replace := EditInput{Path: "/a", OldString: "x", NewString: "y"}
	tests := []struct {
		name string
		tool string
		raw  string
		want EditInput
	}{
		{name: "Copilot replace fields", tool: ToolStrReplaceEditor, raw: `{"path":"/a","old_str":"x","new_str":"y"}`, want: replace},
		{name: "Claude replace fields", tool: ToolEditClaude, raw: `{"file_path":"/a","old_string":"x","new_string":"y"}`, want: replace},
		{name: "patch", tool: ToolApplyPatch, raw: `{"patch":"*** Begin Patch"}`, want: EditInput{Patch: "*** Begin Patch"}},
		{name: "whole file", tool: ToolStrReplaceEditor, raw: `{"path":"/a","file_text":"hello"}`, want: EditInput{Path: "/a", Content: "hello"}},
		{name: "content", tool: ToolEdit, raw: `{"path":"/b","content":"z"}`, want: EditInput{Path: "/b", Content: "z"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := Input{Input: common.NewInput(tt.tool, json.RawMessage(tt.raw))}
			if got, ok := in.AsEdit(); !ok || got != tt.want {
				t.Fatalf("AsEdit() = %+v, %v, want %+v", got, ok, tt.want)
			}
		})
	}
}
