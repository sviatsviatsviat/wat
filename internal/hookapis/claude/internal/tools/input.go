package tools

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Input is the tool input payload on a Claude Code hook event.
type Input struct {
	common.Input
}

// NewInput returns an Input bound to the native tool name and raw JSON.
// It panics if both tool and raw are empty.
func NewInput(tool string, raw json.RawMessage) Input {
	return Input{Input: common.NewInput(tool, raw)}
}
