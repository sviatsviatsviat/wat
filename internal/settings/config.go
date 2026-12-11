package settings

// Config is a repository's .wat.json, the one dependency of a module.
type Config interface {
	// BindSettings merges the object named name of the file over settings, a
	// pointer to the module's settings holding their defaults, and validates
	// the result with Decode. A module that the file omits keeps its defaults.
	// The Config collects the problems rather than returning them, and
	// settings holds a usable value even when there are some, so the module
	// registers either way.
	BindSettings(name string, settings any)
}

// Switch is the settings of a check that has none but whether it runs.
type Switch struct {
	// Enabled is whether the check runs, when its module is enabled.
	Enabled bool `json:"enabled"`
}
