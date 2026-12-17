package common

import "github.com/sviatsviatsviat/wat/internal/core/hooks"

// ReasonEvent is event E of an agent, whose hooks only give the agent a
// reason. E keeps the outputs of two events distinct types.
type ReasonEvent[E any] struct {
	target hooks.Target
}

// NewReasonEvent returns event E, named name by agent.
func NewReasonEvent[E any](agent, name string) ReasonEvent[E] {
	return ReasonEvent[E]{target: hooks.Target{Agent: agent, Event: name}}
}

// Target returns the target of the event.
func (e ReasonEvent[E]) Target() hooks.Target {
	return e.target
}

// Output returns a response that gives the agent reason.
func (e ReasonEvent[E]) Output(reason string) *ReasonOutput[E] {
	return &ReasonOutput[E]{reason: reason}
}

// ReasonResponder joins the reasons of every hook's output of event E, as no
// response ends the run, and encodes the joined output with encode.
func ReasonResponder[E any](encode func(*ReasonOutput[E]) ([]byte, int, error)) hooks.Responder {
	return hooks.NewResponder(func(acc, out *ReasonOutput[E]) *ReasonOutput[E] {
		return &ReasonOutput[E]{reason: joinReasons(acc.reason, out.reason)}
	}, nil, encode)
}
