package copilot

import (
	"encoding/json"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/agents/common"
)

// AsEditInput returns the edit tool input when in is for edit, Edit,
// str_replace_editor, or apply_patch. Claude-format and text-editor field
// aliases are normalized onto EditInput.
func AsEditInput(in common.Input) (EditInput, bool) {
	if !toolNameFold(in.Name(), toolEdit, toolEditClaude, toolStrReplaceEditor, toolApplyPatch) {
		return EditInput{}, false
	}
	if !in.HasRaw() {
		return EditInput{}, true
	}
	var wire struct {
		Path      string `json:"path"`
		FilePath  string `json:"file_path"`
		Content   string `json:"content"`
		FileText  string `json:"file_text"`
		OldString string `json:"old_string"`
		NewString string `json:"new_string"`
		OldStr    string `json:"old_str"`
		NewStr    string `json:"new_str"`
		Patch     string `json:"patch"`
	}
	if json.Unmarshal(in.Raw(), &wire) != nil {
		return EditInput{}, false
	}
	return EditInput{
		Path:      firstNonEmpty(wire.Path, wire.FilePath),
		Content:   firstNonEmpty(wire.Content, wire.FileText),
		OldString: firstNonEmpty(wire.OldString, wire.OldStr),
		NewString: firstNonEmpty(wire.NewString, wire.NewStr),
		Patch:     wire.Patch,
	}, true
}

// EditInput is the input schema for the edit tool.
type EditInput struct {
	Path      string `json:"path"`
	Content   string `json:"content,omitempty"`
	OldString string `json:"old_string,omitempty"`
	NewString string `json:"new_string,omitempty"`
	Patch     string `json:"patch,omitempty"`
}

const toolEdit = "edit"

const toolEditClaude = "Edit"

const toolStrReplaceEditor = "str_replace_editor"

const toolApplyPatch = "apply_patch"

func toolNameFold(got string, want ...string) bool {
	for _, name := range want {
		if strings.EqualFold(got, name) {
			return true
		}
	}
	return false
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
