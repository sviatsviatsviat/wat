package setting

// Store is the settings of every module of a project, which the composition
// root hands to each module when it builds it. Reading the configuration and
// writing the files of wat init are its two implementations, so a module binds
// its settings the same way for both.
type Store interface {
	// Module returns the Source of the module named name: its
	// .wat/<name>.toml. A module without a file gets a Source that yields the
	// defaults.
	Module(name string) Source
}

// Source is where the settings of one module come from. A module binds each
// table of its file once, while it builds its checks and hooks, and hands
// them the bound values; a table that no Bind binds holds no keys. It also
// tells which of the module's checks and hooks are switched on, which the
// Registry reads after the module is built.
type Source interface {
	// Enabled reports whether the module is switched on, which switches on its
	// hooks. In the configuration it is whether the module's file exists.
	Enabled() bool
	// CheckEnabled reports whether the check named name is switched on: the
	// module is enabled and its [checks.<name>] table sets enabled to true. It
	// is false for a table without a valid enabled key, which the Store reports
	// as a problem.
	CheckEnabled(name string) bool
	// Check fills s from the module's [checks.<name>] table, except the
	// enabled key, which the configuration owns. A key the table omits keeps
	// its default. It reports no error: the Store collects the problems of the
	// table, and s holds a usable value even when there are some.
	Check(name string, s Settings)
	// Hooks fills s from the module's [hooks] table, the settings its hooks
	// share, in the same way as Check.
	Hooks(s Settings)
}
