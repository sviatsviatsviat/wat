package tools

// ToolWrite is the file write tool.
const ToolWrite = "Write"

// WriteInput is the input schema for the Write tool.
type WriteInput struct {
	FilePath string `json:"file_path"`
	Content  string `json:"content"`
}
