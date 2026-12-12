package settings

import "fmt"

type fieldError struct {
	path string
	err  error
}

func (e *fieldError) Error() string {
	return fmt.Sprintf("%s: %s", e.path, e.err)
}

func (e *fieldError) Unwrap() error {
	return e.err
}
