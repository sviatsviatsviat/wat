package common

import (
	"encoding/json"
)

// EncodeJSON encodes a hook payload and returns the exit code chosen by its
// native caller. It returns any JSON encoding error with that exit code.
func EncodeJSON(value any, exit int) ([]byte, int, error) {
	body, err := json.Marshal(value)
	return body, exit, err
}

// EncodeObject encodes a JSON hook response at exit 0. An empty object leaves
// stdout silent.
func EncodeObject(fields map[string]any) ([]byte, int, error) {
	if len(fields) == 0 {
		return nil, 0, nil
	}
	return EncodeJSON(fields, 0)
}

// EncodeStringField encodes the JSON hook response {key: value} at exit 0. An
// empty value leaves stdout silent, so a response that sets no field writes
// nothing.
func EncodeStringField(key, value string) ([]byte, int, error) {
	if value == "" {
		return nil, 0, nil
	}
	return EncodeJSON(map[string]any{key: value}, 0)
}

// CloneBytes copies raw bytes into an independent json.RawMessage.
func CloneBytes(raw []byte) json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	return append(json.RawMessage(nil), raw...)
}
