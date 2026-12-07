package tools

// ToolBash is the shell execution tool.
const ToolBash = "Bash"

// BashInput is the input schema for the Bash tool.
type BashInput struct {
	Command         string `json:"command"`
	Description     string `json:"description,omitempty"`
	Timeout         int    `json:"timeout,omitempty"`
	RunInBackground bool   `json:"run_in_background,omitempty"`
}
