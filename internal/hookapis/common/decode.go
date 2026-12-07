package common

import "encoding/json"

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

// BoundEventTarget builds the target of an event that needs a validation or
// normalization step after decoding. A nil after performs plain JSON decoding.
func BoundEventTarget[T Event](c *Codec, name string, after func(*T, []byte) error) Target {
	return c.Target(name, func(raw []byte) (Event, error) {
		return DecodeEventErr(c, raw, after)
	})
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
