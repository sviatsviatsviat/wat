package common

import "github.com/sviatsviatsviat/wat/internal/core/hooks"

// Events collects the decoders and responders of an agent's native events, keyed
// by Target. The zero Events holds none.
type Events struct {
	Decoders   map[hooks.Target]Decoder
	Responders map[hooks.Target]Responder
}

// Add registers decode and responder for target, replacing any it holds.
func (e *Events) Add(target hooks.Target, decode Decoder, responder Responder) {
	if e.Decoders == nil {
		e.Decoders, e.Responders = map[hooks.Target]Decoder{}, map[hooks.Target]Responder{}
	}
	e.Decoders[target], e.Responders[target] = decode, responder
}
