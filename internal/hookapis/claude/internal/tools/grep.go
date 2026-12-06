package tools

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// ToolGrep is the grep tool.
const ToolGrep = "Grep"

// GrepInput is the input schema for the Grep tool.
type GrepInput = common.GrepInput

// AsGrep returns the Grep tool input when this payload is for Grep.
func (in Input) AsGrep() (GrepInput, bool) {
	return common.As[GrepInput](in.Input, ToolGrep)
}
