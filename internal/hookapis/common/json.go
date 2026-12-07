package common

import (
	"encoding/json"
	"strings"
)

const (
	jsonNull = "null"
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

// NullToNil returns nil when raw is empty or JSON null; otherwise raw unchanged.
// Surrounding JSON whitespace around null is ignored.
func NullToNil(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 || strings.TrimSpace(string(raw)) == jsonNull {
		return nil
	}
	return raw
}

// RawObjectField returns a copy of the JSON object field named key.
// Missing, empty, and null fields yield nil.
func RawObjectField(raw json.RawMessage, key string) json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return nil
	}
	b, ok := fields[key]
	if !ok || len(b) == 0 || string(b) == jsonNull {
		return nil
	}
	return CloneBytes(b)
}

// RawToText extracts a best-effort textual form of a tool_response value.
func RawToText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return string(raw)
}
