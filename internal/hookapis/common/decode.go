package common

import "encoding/json"

func decodeAsAndThenErr[T any](raw []byte, after func(*T, []byte) error) (T, error) {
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
		return decodeEventErr(c, raw, after)
	})
}

func decodeEventErr[T Event](c *Codec, raw []byte, after func(*T, []byte) error) (Event, error) {
	ev, err := decodeAsAndThenErr(raw, after)
	if err != nil {
		return nil, c.WrapDecodeError(ev, err)
	}
	return ev, nil
}
