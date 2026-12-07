package tools

// ToolRead is the file read tool.
const ToolRead = "Read"

// ReadInput is the input schema for the Read tool.
type ReadInput struct {
	Path string `json:"path"`
}
