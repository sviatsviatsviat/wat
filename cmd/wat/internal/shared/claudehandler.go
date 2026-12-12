package shared

// ClaudeHandler is a Claude Code hook handler definition.
type ClaudeHandler struct {
	// Type is the handler kind: command, http, mcp_tool, prompt, or agent.
	Type string `json:"type"`
	// Command is the shell command for command-type handlers.
	Command string `json:"command,omitempty"`
}
