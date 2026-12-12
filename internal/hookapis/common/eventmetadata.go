package common

// EventMetadata gives an event its EventName and Target methods from D's zero
// value. Embed it with json:"-".
type EventMetadata[D interface{ Target() Target }] struct{}

// Target returns the agent, native event name, and decoder supplied by D.
func (EventMetadata[D]) Target() Target {
	var definition D
	return definition.Target()
}

// EventName returns the native event name from the target definition.
func (m EventMetadata[D]) EventName() string { return m.Target().Event }
