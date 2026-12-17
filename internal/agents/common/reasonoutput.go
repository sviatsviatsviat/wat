package common

// ReasonOutput is the response of a [ReasonEvent]. Nil is a no-op.
type ReasonOutput[E any] struct {
	reason string
}

// Reason returns the reason for the agent; it can be empty.
func (o *ReasonOutput[E]) Reason() string {
	return o.reason
}
