package settings

// Config is a repository's .wat.json, which the settings of modules are bound
// from.
type Config interface {
	// BindSettings merges the file's object name over settings, a pointer to
	// the module's defaults. Problems are recorded, not returned, so the
	// module registers either way.
	BindSettings(name string, settings any)
}
