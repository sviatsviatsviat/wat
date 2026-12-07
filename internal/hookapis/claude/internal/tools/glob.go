package tools

// ToolGlob is the glob tool.
const ToolGlob = "Glob"

// GlobInput is the input schema for the Glob tool.
type GlobInput struct {
	Pattern string `json:"pattern"`
	Path    string `json:"path,omitempty"`
}
