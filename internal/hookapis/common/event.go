package common

// Event is a decoded native hook event, which names the Target it was decoded
// for. Every native event package's Event implements it, which is what lets
// ResultHook and ObserveHook be written once for all of them.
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
	// warnings lists non-fatal issues (e.g. last-wins overwrite of updatedInput).
	Merge(other Output) (merged Output, warnings []string, err error)
	// Stop reports whether the dispatcher skips the remaining hooks of the
	// event after this output. It is true for an output that settles the
	// event: a denied action, or an agent told to stop entirely. It is false for an output that keeps the agent
	// working, such as a Stop or SubagentStop follow-up, so that every hook
	// runs and their reasons are merged into one response.
	Stop() bool
}

// BodyOnStderr is an optional Output extension. When BodyOnStderr returns true,
// the dispatcher writes Encode's body to stderr instead of stdout. Native outputs use this
// when a host ignores stdout for a given exit code and reads the reason from
// stderr (for example Claude BlockExit).
type BodyOnStderr interface {
	BodyOnStderr() bool
}

// Target is one native event a hook can receive: which agent sends it, under
// what name, and how to turn its payload into a typed Event. Every native event
// package exports its own Target; wat hook decodes a payload once with the
// matching Target's Decode and hands the result to each hook that lists it.
type Target struct {
	// Agent is the native dialect that sends the event, for example "claude".
	// It is the agent package's dialect constant and is never empty.
	Agent string
	// Event is the event's native name as the agent writes it, for example
	// "PreToolUse". With Agent it identifies the Target, and it equals the
	// EventName of the Event that Decode returns.
	Event string
	// Decode parses one raw hook payload into the event package's Event type.
	// It wraps failures with the agent's decode error sentinels and never
	// returns a zero event for a payload that did not decode.
	Decode func(raw []byte) (Event, error)
}
