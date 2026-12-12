package common

// Event is a decoded native hook event, which names its Target; this lets
// ResultHook serve every native event.
type Event interface {
	// Target returns the native agent, event name and decoder of the event
	// type. It does not depend on the receiver's value, so the zero Event
	// answers it.
	Target() Target
}

// Decoder parses raw JSON into a decoded event value.
type Decoder func(raw []byte) (Event, error)

// Output is a hook response. Concrete per-agent types implement IsZero, Encode,
// Merge, and Stop.
type Output interface {
	IsZero() bool
	Encode() (stdout []byte, exit int, err error)
	// Merge combines other into the receiver. other must be the same concrete type.
	// warnings lists non-fatal issues (e.g. last-wins overwrite of a message).
	Merge(other Output) (merged Output, warnings []string, err error)
	// Stop reports whether the dispatcher skips the remaining hooks: true for
	// a settled event, such as a denial, false to keep the agent working.
	Stop() bool
}

// BodyOnStderr is an optional Output extension: true sends the body to stderr,
// for hosts that ignore stdout for an exit code.
type BodyOnStderr interface {
	BodyOnStderr() bool
}

// Target is one native event a hook can receive. wat hook decodes a payload
// once with the matching Target's Decode, then calls every hook listing it.
type Target struct {
	// Agent is the native dialect that sends the event, for example "claude".
	// It is the agent package's dialect constant and is never empty.
	Agent string
	// Event is the agent's own event name, such as "PreToolUse"; it equals the
	// EventName of the decoded Event.
	Event string
	// Decode parses a raw payload, wrapping failures with the agent's decode
	// sentinels. It never returns a zero event for a bad payload.
	Decode func(raw []byte) (Event, error)
}
