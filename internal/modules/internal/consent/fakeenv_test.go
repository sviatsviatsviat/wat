package consent

type fakeEnv struct{ root string }

func (e fakeEnv) Root() string { return e.root }
