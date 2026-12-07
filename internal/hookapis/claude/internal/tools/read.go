package tools

// ToolRead is the file read tool.
const ToolRead = "Read"

// ReadInput is the input schema for the Read tool.
type ReadInput struct {
	FilePath string `json:"file_path"`
	Offset   int    `json:"offset,omitempty"`
	Limit    int    `json:"limit,omitempty"`
}
