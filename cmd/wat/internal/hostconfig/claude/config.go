package claude

import (
	"encoding/json"
)

// Settings is the Claude Code settings.json hooks section shape.
type Settings struct {
	// Hooks maps event names to matcher groups.
	Hooks map[string][]MatcherGroup `json:"hooks"`
	// DisableAllHooks disables every hook when true.
	DisableAllHooks bool `json:"disableAllHooks,omitempty"`
}

// MatcherGroup is a Claude Code hook matcher group.
type MatcherGroup struct {
	// Matcher is the tool or event matcher string.
	Matcher string `json:"matcher,omitempty"`
	// If is a Claude-only group-level permission rule when present.
	If json.RawMessage `json:"if,omitempty"`
	// Hooks holds native handler JSON blobs.
	Hooks []json.RawMessage `json:"hooks"`
}
