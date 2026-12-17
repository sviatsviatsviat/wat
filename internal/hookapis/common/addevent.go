package common

import (
	"encoding/json"
	"fmt"
)

// AddEvent registers target of agent dialect in e: events decode into T, which
// a non-nil after validates, and are answered through responder.
func AddEvent[T any](e *Events, dialect string, target Target, after func(*T, []byte) error, responder Responder) {
	if e.Decoders == nil {
		e.Decoders, e.Responders = map[Target]Decoder{}, map[Target]Responder{}
	}
	e.Decoders[target] = decoderOf(dialect, after)
	e.Responders[target] = responder
}

func decoderOf[T any](dialect string, after func(*T, []byte) error) Decoder {
	return func(raw []byte) (any, error) {
		ev, err := decodeAsAndThenErr(raw, after)
		if err != nil {
			return nil, fmt.Errorf("%s: decode %T: %w", dialect, ev, err)
		}
		return ev, nil
	}
}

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
