package hooktest

type emptyEnv struct{}

// Root returns a fixed synthetic repository root.
func (emptyEnv) Root() string { return "/repo" }

// Settings returns nil: the module takes no settings.
func (emptyEnv) Settings() any { return nil }
