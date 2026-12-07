package claude

// Handler is a Claude Code hook handler definition.
type Handler struct {
	// Type is the handler kind: command, http, mcp_tool, prompt, or agent.
	Type string `json:"type"`
	// Command is the shell command for command-type handlers.
	Command string `json:"command,omitempty"`
}
