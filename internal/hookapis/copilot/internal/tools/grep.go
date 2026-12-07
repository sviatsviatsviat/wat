package tools

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// Canonical grep tool names accepted by [Input.AsGrep].
const (
	ToolGrep       = "grep"
	ToolGrepClaude = "Grep"
	ToolRG         = "rg"
)

// GrepInput is the input schema for the grep tool.
type GrepInput = common.GrepInput
