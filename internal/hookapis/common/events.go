package common

// Events collects the decoders and responders of an agent's native events, keyed
// by Target. The zero Events holds none.
type Events struct {
	Decoders   map[Target]Decoder
	Responders map[Target]Responder
}

// Add registers decode and responder for target, replacing any it holds.
func (e *Events) Add(target Target, decode Decoder, responder Responder) {
	if e.Decoders == nil {
		e.Decoders, e.Responders = map[Target]Decoder{}, map[Target]Responder{}
	}
	e.Decoders[target], e.Responders[target] = decode, responder
}
