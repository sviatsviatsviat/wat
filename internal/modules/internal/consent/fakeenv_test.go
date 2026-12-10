package consent

// fakeEnv is a common.Env with a root.
type fakeEnv struct{ root string }

func (e fakeEnv) Root() string { return e.root }
