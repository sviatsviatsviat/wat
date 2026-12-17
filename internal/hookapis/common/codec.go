package common

import "fmt"

// Codec names an agent, so decode errors say whose payload failed and share
// one sentinel.
type Codec struct {
	dialect string
	decode  error
}

// NewCodec returns the codec of dialect (for example "claude"). decode is the
// agent's sentinel error that WrapDecodeError wraps.
func NewCodec(dialect string, decode error) *Codec {
	return &Codec{dialect: dialect, decode: decode}
}

// Target returns the Target of the native event name of the agent that owns
// this codec.
func (c *Codec) Target(name string) Target {
	return Target{Agent: c.dialect, Event: name}
}

// WrapDecodeError wraps a JSON unmarshal failure for event ev with the agent's
// name and sentinel error, so that errors.Is matches it.
func (c *Codec) WrapDecodeError(ev any, err error) error {
	return fmt.Errorf("%s: decode %T: %w", c.dialect, ev, fmt.Errorf("%w: %w", c.decode, err))
}
