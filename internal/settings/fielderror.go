package settings

import "fmt"

// fieldError is an error of the key at path, relative to the table that
// Field was last applied to.
type fieldError struct {
	path string
	err  error
}

// Error returns "<path>: <message>".
func (e *fieldError) Error() string {
	return fmt.Sprintf("%s: %s", e.path, e.err)
}

// Unwrap returns the error without its path.
func (e *fieldError) Unwrap() error {
	return e.err
}
