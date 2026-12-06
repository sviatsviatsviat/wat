package tools

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// ToolRead is the file read tool.
const ToolRead = "Read"

// ReadInput is the input schema for the Read tool.
type ReadInput struct {
	Path string `json:"path"`
}

// AsRead returns the Read tool input when this payload is for Read.
func (in Input) AsRead() (ReadInput, bool) {
	return common.As[ReadInput](in.Input, ToolRead)
}
