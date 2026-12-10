package common

type fakeEnv struct{}

func (fakeEnv) Root() string { return "/repo" }
