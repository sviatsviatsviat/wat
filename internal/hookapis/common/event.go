package common

// Event is a decoded hook event, which names its Target.
type Event interface {
	// Target returns the agent, event name and decoder of the event
	// type. It does not depend on the receiver's value, so the zero Event
	// answers it.
	Target() Target
}

// Decoder parses raw JSON into a decoded event value.
type Decoder func(raw []byte) (Event, error)

// Output is a hook response. Only an agent's Output is merged and encoded; a
// portable one fails at both.
type Output interface {
	IsZero() bool
	Encode() (stdout []byte, exit int, err error)
	// Merge combines other into the receiver. other must be the same concrete type.
	Merge(other Output) (Output, error)
	// Stop reports whether the dispatcher skips the remaining hooks: true for
	// a settled event, such as a denial, false to keep the agent working.
	Stop() bool
}

// Target is one event a hook can receive. wat hook decodes a payload once with
// the matching Target's Decode, then calls every hook of the event.
type Target struct {
	// Agent is the dialect of the event, for example "claude": the agent
	// package's dialect constant, or the portable model's. It is never empty.
	Agent string
	// Event is the dialect's own name of the event, such as "PreToolUse". For a
	// native event it equals the EventName of the decoded Event.
	Event string
	// Decode parses a raw payload, wrapping failures with the agent's decode
	// sentinels and never returning a zero event. Nil for a portable event.
	Decode func(raw []byte) (Event, error)
}
