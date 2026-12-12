package common

// EventDecoder returns a Decoder that unmarshals into T and wraps failures with c.
func EventDecoder[T Event](c *Codec) Decoder {
	return func(raw []byte) (Event, error) {
		return decodeEvent[T](c, raw, nil)
	}
}

func decodeEvent[T Event](c *Codec, raw []byte, after func(*T, []byte)) (Event, error) {
	ev, err := decodeAsAndThen(raw, after)
	if err != nil {
		return nil, c.WrapDecodeError(ev, err)
	}
	return ev, nil
}

func decodeAsAndThen[T any](raw []byte, after func(*T, []byte)) (T, error) {
	if after == nil {
		return decodeAsAndThenErr[T](raw, nil)
	}
	return decodeAsAndThenErr(raw, func(e *T, b []byte) error {
		after(e, b)
		return nil
	})
}
