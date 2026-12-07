package model

// Envelope carries shared metadata present on every normalized hook event.
type Envelope struct {
	// Agent is the dialect that emitted this hook event (e.g. "claude").
	Agent string
	// Name is the native event name as received.
	Name string
	// Session holds session_id or conversation_id from the native payload.
	Session string
	// Cwd is the working directory from the native payload.
	Cwd string
	// TranscriptPath is the conversation transcript path when provided.
	TranscriptPath string
}

// NewEnvelope returns the envelope of an event that the agent dialect reported
// as the native event name, in the session with the working directory cwd and
// the transcript at transcriptPath. An empty string means the agent did not
// report that value.
func NewEnvelope(agent, name, session, cwd, transcriptPath string) Envelope {
	return Envelope{Agent: agent, Name: name, Session: session, Cwd: cwd, TranscriptPath: transcriptPath}
}
