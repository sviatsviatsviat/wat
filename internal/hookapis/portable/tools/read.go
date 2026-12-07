package tools

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// ToolRead is the normalized name for file read tools.
const ToolRead = common.ToolRead

// ReadInput is the canonical read/view tool input.
type ReadInput struct {
	// Path is the file path (from path or file_path).
	Path string `json:"path"`
	// Offset is the optional start line.
	Offset int `json:"offset,omitempty"`
	// Limit is the optional line limit.
	Limit int `json:"limit,omitempty"`
}
