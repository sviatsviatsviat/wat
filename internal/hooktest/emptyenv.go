package hooktest

type emptyEnv struct{}

func (emptyEnv) Root() string { return "/repo" }
