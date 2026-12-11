package setting

// Config provides the settings read from a repository's .wat.json.
type Config interface {
	// Module returns the Source of the module named name. on is whether the
	// module is enabled when the file does not say, which is the module's own
	// default. A module the file omits gets a Source that yields the defaults.
	Module(name string, on bool) Source
}

// Source reads the settings of one module and records the tables it was asked
// for, so that the configuration can validate and write them.
type Source interface {
	// Name is the name of the module, which Config.Module was given.
	Name() string
	// Enabled reports whether the module is switched on: its enabled key, or
	// the module's default when the file omits it. A disabled module's hooks
	// are dropped and its checks do nothing.
	Enabled() bool
	// Check declares the check named name, merges the module's table for it,
	// except its enabled key, over s, and reports whether the check is
	// switched on: the module is enabled and the table's enabled key is true or
	// omitted. s points at a value holding the defaults, and a nil s is a check
	// without settings, whose table holds only enabled. It reports no error:
	// the Config collects the problems of the table, and s holds a usable
	// value even when there are some.
	Check(name string, s any) bool
	// Hooks merges the module's hooks table over s, which points at a value
	// holding the defaults, in the same way as Check.
	Hooks(s any)
}
