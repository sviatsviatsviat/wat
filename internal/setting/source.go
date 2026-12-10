package setting

// Store is the configuration of every module of a project, which the
// composition root hands to each module when it registers. Reading the
// configuration and building the files of wat init are its two
// implementations, so a module contributes its settings, checks and header the
// same way to both.
type Store interface {
	// Module returns the Source of the module named name: its
	// .wat/<name>.toml. A module without a file gets a Source that yields the
	// defaults.
	Module(name string) Source
}

// Source is the configuration file of one module. A module binds each table
// of its file once, while it makes its checks and hooks, and hands them the
// bound values; a table that no Bind binds holds no keys. The module also
// declares its header and each of its checks to it, which wat init writes and
// the configuration validates the file against. It tells the module its name
// and whether it is switched on, so that a module that is not registers
// nothing, and tells each check whether it is switched on.
type Source interface {
	// Name is the name of the module, which Store.Module was given: the stem
	// of its file.
	Name() string
	// Enabled reports whether the module is switched on, which switches on its
	// hooks. In the configuration it is whether the module's file exists.
	Enabled() bool
	// SetConfigHeader records summary, a one-line description of what the
	// module is for, which wat init writes in the header of the module's
	// file. Reading the configuration ignores it.
	SetConfigHeader(summary string)
	// Check declares the check named name, which summary describes, fills s
	// from the module's [checks.<name>] table, except the enabled key, which
	// the configuration owns, and reports whether the check is switched on:
	// the module is enabled and the table sets enabled to true. A nil s is a
	// check without settings, whose table holds only enabled. A key the table
	// omits keeps its default. It reports no error: the Store collects the
	// problems of the table, including a missing or invalid enabled key, which
	// switches the check off, and s holds a usable value even when there are
	// some.
	Check(name, summary string, s Settings) bool
	// Hooks fills s from the module's [hooks] table, the settings its hooks
	// share, in the same way as Check.
	Hooks(s Settings)
}
