package tools

// Canonical glob tool names accepted by [Input.AsGlob].
const (
	ToolGlob       = "glob"
	ToolGlobClaude = "Glob"
)

// GlobInput is the input schema for the glob tool.
type GlobInput struct {
	Pattern string `json:"pattern"`
	Path    string `json:"path,omitempty"`
}
