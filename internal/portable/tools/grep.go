package tools

import "github.com/sviatsviatsviat/wat/internal/hookkit"

// ToolGrep is the normalized name for grep search tools.
const ToolGrep = hookkit.ToolGrep

// GrepInput is the canonical grep tool input.
type GrepInput = hookkit.GrepInput

// AsGrep returns the grep tool input when this payload is for a grep tool.
func (in Input) AsGrep() (GrepInput, bool) {
	return as[GrepInput](in, ToolGrep)
}
