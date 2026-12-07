package setting

import (
	"errors"
	"fmt"
)

// AtLeast returns the check of an integer key that rejects a value below min.
func AtLeast(min int64) func(int64) error {
	return func(v int64) error {
		if v < min {
			return fmt.Errorf("must be at least %d", min)
		}
		return nil
	}
}

// NotEmpty is the check of a string key that rejects the empty string.
func NotEmpty(v string) error {
	if v == "" {
		return errors.New("must not be empty")
	}
	return nil
}
