package hookkit

import "encoding/json"

// DecodeAsAndThen unmarshals raw into T, then optionally runs after with the
// original stdin bytes (for tool-input construction and similar decode-time work).
func DecodeAsAndThen[T any](raw []byte, after func(*T, []byte)) (T, error) {
	if after == nil {
		return DecodeAsAndThenErr[T](raw, nil)
	}
	return DecodeAsAndThenErr(raw, func(e *T, b []byte) error {
		after(e, b)
		return nil
	})
}

// DecodeAsAndThenErr unmarshals raw into T, then optionally runs after.
// A non-nil error from after fails the decode.
func DecodeAsAndThenErr[T any](raw []byte, after func(*T, []byte) error) (T, error) {
	var ev T
	if err := json.Unmarshal(raw, &ev); err != nil {
		return ev, err
	}
	if after != nil {
		if err := after(&ev, raw); err != nil {
			return ev, err
		}
	}
	return ev, nil
}

// EventDecoder returns a Decoder that unmarshals into T and wraps failures with c.
func EventDecoder[T Event](c *Codec) Decoder {
	return func(raw []byte) (Event, error) {
		return DecodeEvent[T](c, raw, nil)
	}
}

// BoundEventTarget builds the target of an event that needs a validation or
// normalization step after decoding. A nil after performs plain JSON decoding.
func BoundEventTarget[T Event](c *Codec, name string, after func(*T, []byte) error) Target {
	return c.Target(name, func(raw []byte) (Event, error) {
		return DecodeEventErr(c, raw, after)
	})
}

// DecodeEvent unmarshals raw into T, optionally runs after, and wraps failures with c.
func DecodeEvent[T Event](c *Codec, raw []byte, after func(*T, []byte)) (Event, error) {
	ev, err := DecodeAsAndThen(raw, after)
	if err != nil {
		return nil, c.WrapDecodeError(ev, err)
	}
	return ev, nil
}

// DecodeEventErr unmarshals raw into T, optionally runs after, and wraps failures with c.
// Use this when after must fail the decode (for example missing required tool fields).
func DecodeEventErr[T Event](c *Codec, raw []byte, after func(*T, []byte) error) (Event, error) {
	ev, err := DecodeAsAndThenErr(raw, after)
	if err != nil {
		return nil, c.WrapDecodeError(ev, err)
	}
	return ev, nil
}
