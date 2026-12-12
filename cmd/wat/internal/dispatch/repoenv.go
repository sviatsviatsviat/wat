package dispatch

type repoEnv struct {
	root string
}

func (e repoEnv) Root() string { return e.root }
