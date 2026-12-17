package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
)

// ToolWrite is the normalized name for file write tools.
const ToolWrite = common.ToolWrite

// WriteInput is the canonical write/create tool input.
type WriteInput struct {
	// Path is the file path (from path or file_path).
	Path string `json:"path"`
	// Content is the file contents.
	Content string `json:"content"`
}
