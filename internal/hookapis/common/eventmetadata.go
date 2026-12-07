package common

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
