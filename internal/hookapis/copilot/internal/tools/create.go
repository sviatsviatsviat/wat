package tools

// Canonical create/write tool names accepted by [Input.AsCreate].
const (
	ToolCreate = "create"
	ToolWrite  = "Write"
)

// CreateInput is the input schema for the create tool.
type CreateInput struct {
	Path    string `json:"path"`
	Content string `json:"content,omitempty"`
}
