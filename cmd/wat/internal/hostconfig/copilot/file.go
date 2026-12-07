package copilot

import "encoding/json"

// File is the GitHub Copilot hooks.json shape.
type File struct {
	// Hooks maps event names to handler definitions.
	Hooks map[string][]json.RawMessage `json:"hooks"`
}

// HooksMap returns hook entries keyed by event name.
func (f File) HooksMap() map[string][]json.RawMessage {
	return f.Hooks
}
