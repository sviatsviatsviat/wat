package tools

// ToolWrite is the file write tool.
const ToolWrite = "Write"

// EditInput is the input schema for file edit tools.
type EditInput struct {
	Path    string `json:"path"`
	Content string `json:"content,omitempty"`
}
