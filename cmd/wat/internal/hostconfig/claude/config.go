package claude

// Settings is the Claude Code settings.json hooks section shape.
type Settings struct {
	// Hooks maps event names to matcher groups.
	Hooks map[string][]MatcherGroup `json:"hooks"`
	// DisableAllHooks disables every hook when true.
	DisableAllHooks bool `json:"disableAllHooks,omitempty"`
}
