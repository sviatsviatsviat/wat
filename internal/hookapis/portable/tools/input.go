package tools

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Input is the tool input payload on a normalized ToolCall.
type Input struct {
	name string
	raw  json.RawMessage
}

// NewInput returns the Input of the tool with the canonical name and the native
// input JSON raw, which it copies.
func NewInput(canonical string, raw json.RawMessage) Input {
	return Input{name: canonical, raw: common.CloneBytes(raw)}
}

// AsBash returns the bash tool input when this payload is for a shell tool.
func (in Input) AsBash() (BashInput, bool) {
	var v BashInput
	if in.name != ToolBash {
		return v, false
	}
	if len(in.raw) == 0 {
		return v, true
	}
	if json.Unmarshal(in.raw, &v) != nil {
		return BashInput{}, false
	}
	return v, true
}

// AsEdit returns the edit tool input when this payload is for an edit tool.
func (in Input) AsEdit() (EditInput, bool) {
	if in.name != ToolEdit {
		return EditInput{}, false
	}
	var wire struct {
		Path      string `json:"path"`
		FilePath  string `json:"file_path"`
		Content   string `json:"content"`
		OldString string `json:"old_string"`
		NewString string `json:"new_string"`
	}
	if len(in.raw) == 0 {
		return EditInput{}, true
	}
	if json.Unmarshal(in.raw, &wire) == nil {
		path := wire.Path
		if path == "" {
			path = wire.FilePath
		}
		return EditInput{
			Path:      path,
			Content:   wire.Content,
			OldString: wire.OldString,
			NewString: wire.NewString,
		}, true
	}
	return EditInput{}, false
}

// AsWrite returns the write tool input when this payload is for a write tool.
func (in Input) AsWrite() (WriteInput, bool) {
	if in.name != ToolWrite {
		return WriteInput{}, false
	}
	var wire struct {
		Path     string `json:"path"`
		FilePath string `json:"file_path"`
		Content  string `json:"content"`
	}
	if len(in.raw) == 0 {
		return WriteInput{}, true
	}
	if json.Unmarshal(in.raw, &wire) == nil {
		path := wire.Path
		if path == "" {
			path = wire.FilePath
		}
		return WriteInput{Path: path, Content: wire.Content}, true
	}
	return WriteInput{}, false
}
