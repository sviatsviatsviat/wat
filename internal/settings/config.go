package settings

// Config is a repository's .wat.json, the one dependency of a module.
type Config interface {
	// BindSettings merges the file's object name over settings, a pointer to
	// the module's defaults. Problems are recorded, not returned, so the
	// module registers either way.
	BindSettings(name string, settings any)
}

// Switch is the settings of a check that has none but whether it runs.
type Switch struct {
	// Enabled is whether the check runs, when its module is enabled.
	Enabled bool `json:"enabled"`
}
