package common

import (
	"encoding/json"
	"fmt"
)

// Decoder parses raw JSON into a decoded event value.
type Decoder func(raw []byte) (any, error)

// NewDecoder returns the Decoder of events T of agent dialect, which a decode
// error names. A non-nil after validates a decoded event against its payload.
func NewDecoder[T any](dialect string, after func(*T, []byte) error) Decoder {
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
