package common

import (
	"encoding/json"
	"errors"
	"strings"
)

// BindPayload validates the native tool name and binds the named input field
// from raw. An absent field binds an input without raw JSON. An invalid name
// returns missingName and leaves in unchanged.
func (in *Input) BindPayload(tool string, raw []byte, field string, missingName string) error {
	if strings.TrimSpace(tool) == "" {
		return errors.New(missingName)
	}
	*in = NewInput(tool, RawObjectField(raw, field))
	return nil
}

// Input is a tool name bound to raw tool-input JSON, shared by agent SDKs.
type Input struct {
	tool string
	raw  json.RawMessage
}

// NewInput returns an Input bound to the native tool name and raw JSON.
// It panics if both tool and raw are empty.
func NewInput(tool string, raw json.RawMessage) Input {
	if tool == "" && len(raw) == 0 {
		panic("common: NewInput called with empty tool name and empty payload")
	}
	return Input{tool: tool, raw: CloneBytes(raw)}
}

// Name returns the native tool name bound to this input.
func (in Input) Name() string { return in.tool }

// Raw returns a copy of the native tool input JSON.
func (in Input) Raw() json.RawMessage { return CloneBytes(in.raw) }

// HasRaw reports whether this input carries a JSON payload.
func (in Input) HasRaw() bool { return len(in.raw) > 0 }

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

const (
	jsonNull = "null"
)
