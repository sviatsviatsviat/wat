package tools

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Input is the tool input payload on a Claude Code hook event.
type Input struct {
	common.Input
}
