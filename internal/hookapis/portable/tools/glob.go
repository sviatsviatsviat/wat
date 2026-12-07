package tools

// GlobInput is the canonical glob tool input.
type GlobInput struct {
	Pattern string `json:"pattern"`
	Path    string `json:"path,omitempty"`
}
