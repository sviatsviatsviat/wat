package tools

// Canonical shell tool names accepted by [Input.AsBash].
const (
	ToolBash       = "bash"
	ToolPowerShell = "powershell"
	ToolShell      = "shell"
)

// BashInput is the input schema for the bash tool.
type BashInput struct {
	Command string `json:"command"`
}
