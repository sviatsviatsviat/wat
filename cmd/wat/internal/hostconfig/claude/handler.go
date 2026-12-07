package claude

// Handler is a Claude Code hook handler definition.
type Handler struct {
	// Type is the handler kind: command, http, mcp_tool, prompt, or agent.
	Type string `json:"type"`
	// Command is the shell command for command-type handlers.
	Command string `json:"command,omitempty"`
	// Args is the exec-form argument list.
	Args []string `json:"args,omitempty"`
	// Shell is the shell interpreter (bash, powershell).
	Shell string `json:"shell,omitempty"`
	// Async runs the handler asynchronously when true.
	Async bool `json:"async,omitempty"`
	// AsyncRewake wakes the agent after async completion when true.
	AsyncRewake bool `json:"asyncRewake,omitempty"`
	// URL is the HTTP endpoint for http-type handlers.
	URL string `json:"url,omitempty"`
	// Headers are HTTP headers for http-type handlers.
	Headers map[string]string `json:"headers,omitempty"`
	// AllowedEnvVars lists env vars forwarded to http handlers.
	AllowedEnvVars []string `json:"allowedEnvVars,omitempty"`
	// Server is the MCP server name for mcp_tool handlers.
	Server string `json:"server,omitempty"`
	// Tool is the MCP tool name for mcp_tool handlers.
	Tool string `json:"tool,omitempty"`
	// Input is the MCP tool input for mcp_tool handlers.
	Input map[string]any `json:"input,omitempty"`
	// Prompt is the prompt text for prompt and agent handlers.
	Prompt string `json:"prompt,omitempty"`
	// Model is the model name for agent handlers.
	Model string `json:"model,omitempty"`
	// Timeout is the handler timeout in seconds.
	Timeout int `json:"timeout,omitempty"`
	// StatusMessage is the status message shown while the handler runs.
	StatusMessage string `json:"statusMessage,omitempty"`
	// Once runs the handler only once per session when true.
	Once bool `json:"once,omitempty"`
}

// TimeoutSeconds returns the configured handler timeout in seconds.
func (h Handler) TimeoutSeconds() int {
	return h.Timeout
}
