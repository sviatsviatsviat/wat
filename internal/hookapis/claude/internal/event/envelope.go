package event

// Envelope holds fields shared by every Claude Code hook event payload.
type Envelope struct {
	// SessionID is the Claude session identifier.
	SessionID string `json:"session_id"`
	// TranscriptPath is the conversation transcript path.
	TranscriptPath string `json:"transcript_path"`
	// Cwd is the working directory.
	Cwd string `json:"cwd"`
	// AgentID is the subagent identifier inside subagent events.
	AgentID string `json:"agent_id,omitempty"`
	// AgentType is the subagent type inside subagent events.
	AgentType string `json:"agent_type,omitempty"`
}
