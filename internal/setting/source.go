package setting

// Store provides the settings read from a repository’s .wat/*.toml files.
type Store interface {
	// Module returns the Source of the module named name: its
	// .wat/<name>.toml. A module without a file gets a Source that yields the
	// defaults.
	Module(name string) Source
}

// Source reads the settings of one module and records the tables used for validation.
type Source interface {
	// Name is the name of the module, which Store.Module was given: the stem
	// of its file.
	Name() string
	// Enabled reports whether the module is switched on, which switches on its
	// hooks. In the configuration it is whether the module's file exists.
	Enabled() bool
	// Check declares the check named name, fills s
	// from the module's [checks.<name>] table, except the enabled key, which
	// the configuration owns, and reports whether the check is switched on:
	// the module is enabled and the table sets enabled to true. A nil s is a
	// check without settings, whose table holds only enabled. A key the table
	// omits keeps its default. It reports no error: the Store collects the
	// problems of the table, including a missing or invalid enabled key, which
	// switches the check off, and s holds a usable value even when there are
	// some.
	Check(name string, s Settings) bool
	// Hooks fills s from the module's [hooks] table, the settings its hooks
	// share, in the same way as Check.
	Hooks(s Settings)
}
