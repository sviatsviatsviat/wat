package event

// Envelope holds fields shared by every Cursor hook event payload.
//
// It holds the fields of Cursor's documented common input schema that wat reads.
// A payload must include hook_event_name.
type Envelope struct {
	// ConversationID is the Cursor conversation identifier.
	ConversationID string `json:"conversation_id"`
	// TranscriptPath is the conversation transcript path when present.
	TranscriptPath *string `json:"transcript_path"`
	// Cwd is the working directory.
	Cwd string `json:"cwd"`
	// SessionID is a fallback session identifier when conversation_id is absent.
	SessionID string `json:"session_id"`
}
