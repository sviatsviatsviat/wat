package common

type fakeEnv struct{}

func (fakeEnv) Root() string { return "/repo" }

func (fakeEnv) Settings() any { return nil }
