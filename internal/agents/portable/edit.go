package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
)

// ToolEdit is the normalized name for file edit tools.
const ToolEdit = common.ToolEdit

// EditInput is the canonical edit tool input.
type EditInput struct {
	// Path is the file path (from path or file_path).
	Path string `json:"path"`
	// Content is replacement content when provided by the agent dialect.
	Content string `json:"content,omitempty"`
	// OldString is the text to replace (Claude Edit).
	OldString string `json:"old_string,omitempty"`
	// NewString is the replacement text (Claude Edit).
	NewString string `json:"new_string,omitempty"`
}
