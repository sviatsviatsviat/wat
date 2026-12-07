package ok

// Output is the interface of the output class and shares its file.
type Output interface{ Write() }

type output struct{}

func (output) Write() {}
