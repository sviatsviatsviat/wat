package copilot

// Dialect is the name of the GitHub Copilot agent in --agent flags, targets and
// installed commands.
const Dialect = "copilot"

// Envelope holds fields shared by every GitHub Copilot hook event payload. Only
// PascalCase event names with snake_case fields, including hook_event_name, are
// read: https://docs.github.com/en/copilot/reference/hooks-reference
type Envelope struct {
	// SessionID is the session identifier.
	SessionID string `json:"session_id"`
	// Cwd is the working directory.
	Cwd string `json:"cwd"`
	// TranscriptPath is the conversation transcript path.
	TranscriptPath string `json:"transcript_path"`
}
