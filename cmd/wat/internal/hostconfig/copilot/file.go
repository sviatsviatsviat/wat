package copilot

import "encoding/json"

// File is the GitHub Copilot hooks.json shape.
type File struct {
	// Version is the hooks file schema version.
	Version int `json:"version"`
	// DisableAllHooks disables every hook in this file when true.
	DisableAllHooks bool `json:"disableAllHooks,omitempty"`
	// Hooks maps event names to handler definitions.
	Hooks map[string][]json.RawMessage `json:"hooks"`
}

// HooksMap returns hook entries keyed by event name.
func (f File) HooksMap() map[string][]json.RawMessage {
	return f.Hooks
}
