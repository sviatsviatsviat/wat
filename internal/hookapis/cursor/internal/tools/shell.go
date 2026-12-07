package tools

// ToolShell is the shell execution tool.
const ToolShell = "Shell"

// ShellInput is the input schema for the Shell tool.
type ShellInput struct {
	Command string `json:"command"`
}
