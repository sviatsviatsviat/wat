package portable

import "github.com/sviatsviatsviat/wat/internal/agents/common"

// ToolBash is the normalized name for shell execution tools.
const ToolBash = common.ToolBash

// BashInput is the canonical shell tool input.
type BashInput struct {
	Command string `json:"command"`
}
