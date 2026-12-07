package e2e_test

type buildError struct {
	err error
	out []byte
}

func (e *buildError) Error() string {
	return e.err.Error() + "\n" + string(e.out)
}
