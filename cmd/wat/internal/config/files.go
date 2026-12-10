package config

import (
	"errors"
	"fmt"
)

// Files holds the settings read from a repository and tracks the bindings used during registration.
type Files struct {
	store
	files []file
}

// Validate checks each file against the declarations bound since Read, returning
// all file errors in filename order. Call it after registration and before execution.
func (f *Files) Validate() error {
	var errs []error
	for _, file := range f.files {
		var err error
		src, ok := f.store[file.stem]
		switch {
		case !ok || !src.asked:
			err = fmt.Errorf("no module named %q", file.stem)
		case file.err != nil:
			err = file.err
		default:
			err = validate(src)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", file.name, err))
		}
	}
	return errors.Join(errs...)
}
