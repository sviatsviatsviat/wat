package event

// Envelope holds fields shared by every GitHub Copilot hook event payload.
type Envelope struct {
	// SessionID is the session identifier.
	SessionID string `json:"session_id"`
	// Cwd is the working directory.
	Cwd string `json:"cwd"`
	// TranscriptPath is the conversation transcript path.
	TranscriptPath string `json:"transcript_path"`
}
