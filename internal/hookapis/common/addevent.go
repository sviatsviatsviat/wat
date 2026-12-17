package common

import (
	"encoding/json"
	"fmt"
)

// AddEvent registers target of agent dialect in e: events decode into T, which
// a non-nil after validates, and are answered with O, whose Stop reports
// whether to skip hooks.
func AddEvent[T any, O response[O]](e *Events, dialect string, target Target, after func(*T, []byte) error) {
	if e.Decoders == nil {
		e.Decoders, e.Responders = map[Target]Decoder{}, map[Target]Responder{}
	}
	e.Decoders[target] = decoderOf(dialect, after)
	e.Responders[target] = responderOf[O]()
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

type response[O any] interface {
	Encode() (stdout []byte, exit int, err error)
	Merge(other O) O
	Stop() bool
}

func responderOf[O response[O]]() Responder {
	return Responder{
		Fold: func(acc, out any) (any, bool, error) {
			next, ok := out.(O)
			if !ok {
				var want O
				return nil, false, errMergeType(want, out)
			}
			if acc != nil {
				next = acc.(O).Merge(next)
			}
			return next, next.Stop(), nil
		},
		Encode: func(acc any) ([]byte, int, error) { return acc.(O).Encode() },
	}
}

func errMergeType(want, got any) error {
	return fmt.Errorf("merge type mismatch: want %T, got %T", want, got)
}
