package ok

const limit = 1

type Deps struct{}

func (*Deps) size() int { return limit }
