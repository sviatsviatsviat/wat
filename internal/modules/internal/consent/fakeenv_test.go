package consent

// fakeEnv is a common.Env with a root and no settings.
type fakeEnv struct{ root string }

func (e fakeEnv) Root() string { return e.root }

func (fakeEnv) Settings() any { return nil }
