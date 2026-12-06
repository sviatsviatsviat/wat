package hookkit

import "fmt"

// Codec names an agent for the errors that decoding its payloads returns. Each
// agent holds its own Codec so that decode errors say which agent's payload
// failed and share one sentinel.
type Codec struct {
	dialect string
	decode  error
}

// NewCodec returns the codec of dialect (for example "claude"). decode is the
// agent's sentinel error that WrapDecodeError wraps.
func NewCodec(dialect string, decode error) *Codec {
	return &Codec{dialect: dialect, decode: decode}
}

// Target associates a native event name and its decoder with the agent that
// owns this codec. decode must be non-nil and decode only this event's payload.
func (c *Codec) Target(name string, decode Decoder) Target {
	return Target{Agent: c.dialect, Event: name, Decode: decode}
}

// WrapDecodeError wraps a JSON unmarshal failure for event ev with the agent's
// name and sentinel error, so that errors.Is matches it.
func (c *Codec) WrapDecodeError(ev any, err error) error {
	return fmt.Errorf("%s: decode %T: %w", c.dialect, ev, fmt.Errorf("%w: %w", c.decode, err))
}
