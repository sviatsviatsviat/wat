package hooktest

type emptyEnv struct{}

// Root returns a fixed synthetic repository root.
func (emptyEnv) Root() string { return "/repo" }
