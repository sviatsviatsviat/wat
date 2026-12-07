package tools

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// ToolGlob is the normalized name for glob search tools.
const ToolGlob = common.ToolGlob

// GlobInput is the canonical glob tool input.
type GlobInput struct {
	Pattern string `json:"pattern"`
	Path    string `json:"path,omitempty"`
}
