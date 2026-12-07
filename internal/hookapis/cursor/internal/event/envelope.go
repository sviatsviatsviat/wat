package event

// Envelope holds fields shared by every Cursor hook event payload.
//
// It mirrors Cursor's documented common input schema, including optional
// model_id and model_params when the host provides them.
type Envelope struct {
	// ConversationID is the Cursor conversation identifier.
	ConversationID string `json:"conversation_id"`
	// Model is the legacy model slug configured for the composer that triggered
	// the hook, when present on the wire.
	Model string `json:"model"`
	// TranscriptPath is the conversation transcript path when present.
	TranscriptPath *string `json:"transcript_path"`
	// Cwd is the working directory.
	Cwd string `json:"cwd"`
	// SessionID is a fallback session identifier when conversation_id is absent.
	SessionID string `json:"session_id"`
}
