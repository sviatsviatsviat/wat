package e2e_test

import "fmt"

type buildError struct {
	err error
	out []byte
}

func (e *buildError) Error() string {
	return fmt.Sprintf("%s\n%s", e.err.Error(), string(e.out))
}
