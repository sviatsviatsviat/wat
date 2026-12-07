package cursor

// Handler is a Cursor hook handler definition.
type Handler struct {
	// Command is the shell command for command-type handlers.
	Command string `json:"command,omitempty"`
	// Type is the handler kind: command or prompt.
	Type string `json:"type,omitempty"`
	// Prompt is the prompt text for prompt handlers.
	Prompt string `json:"prompt,omitempty"`
	// Matcher is the tool or event matcher string.
	Matcher string `json:"matcher,omitempty"`
	// Timeout is the handler timeout in seconds.
	Timeout int `json:"timeout,omitempty"`
	// LoopLimit is the per-script auto follow-up cap for stop/subagentStop when
	// set. Cursor defaults to 5 when omitted; authors configure this in
	// hooks.json (native null means unlimited; this field cannot encode null).
	LoopLimit int `json:"loop_limit,omitempty"`
	// FailClosed makes handler errors fail-closed when set. Cursor docs recommend
	// true for security-critical beforeMCPExecution hooks so crash, timeout, or
	// invalid JSON blocks the tool instead of allowing it through.
	FailClosed bool `json:"failClosed,omitempty"`
}

// TimeoutSeconds returns the configured timeout in seconds.
func (h Handler) TimeoutSeconds() int {
	return h.Timeout
}
