package common

// Decoder parses raw JSON into a decoded event value.
type Decoder func(raw []byte) (any, error)

// Events collects the decoders and responders of an agent's native events, keyed
// by Target. The zero Events holds none.
type Events struct {
	Decoders   map[Target]Decoder
	Responders map[Target]Responder
}
