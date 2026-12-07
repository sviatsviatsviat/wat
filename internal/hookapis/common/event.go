package common

// Event is implemented by every decoded per-agent hook event.
type Event interface {
	EventName() string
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

// ResponseState provides encoding and type-checked merge for a native response
// T. F implements the event's wire and merge rules.
type ResponseState[T interface{ responseFields() F }, F interface {
	EncodeFields() ([]byte, int, error)
	MergeFields(F) (Output, []string, error)
}] struct {
	// Fields holds the payload fields of this response.
	Fields F
}

func (s ResponseState[T, F]) responseFields() F { return s.Fields }

// Encode delegates to the event's field encoder.
func (s ResponseState[T, F]) Encode() ([]byte, int, error) { return s.Fields.EncodeFields() }

// Merge checks the concrete native response type before merging its fields.
func (s ResponseState[T, F]) Merge(other Output) (Output, []string, error) {
	peer, ok := other.(T)
	if !ok {
		return nil, nil, ErrMergeType(peer, other)
	}
	return s.Fields.MergeFields(peer.responseFields())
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

// EventMetadata gives a native event its EventName and Target methods. The
// zero value of D supplies that event's target. Embed it with json:"-" because
// it describes the event type independently of the payload.
type EventMetadata[D interface{ Target() Target }] struct{}

// Target returns the agent, native event name, and decoder supplied by D.
func (EventMetadata[D]) Target() Target {
	var definition D
	return definition.Target()
}

// EventName returns the native event name from the target definition.
func (m EventMetadata[D]) EventName() string { return m.Target().Event }
