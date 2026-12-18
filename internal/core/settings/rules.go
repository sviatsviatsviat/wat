package settings

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// AtLeast rejects v below min. Its message completes "<key>: ".
func AtLeast(v, min int64) error {
	if v < min {
		return fmt.Errorf("must be at least %d", min)
	}
	return nil
}

// NotEmpty rejects the empty string. Its message completes "<key>: ".
func NotEmpty(v string) error {
	if v == "" {
		return errors.New("must not be empty")
	}
	return nil
}

// RepoDir rejects a v that is not a subdirectory of the repository: empty,
// absolute, outside the repository or the root itself. Its message completes
// "<key>: ".
func RepoDir(v string) error {
	slash := filepath.ToSlash(v)
	switch clean := path.Clean(slash); {
	case v == "":
		return errors.New("must not be empty")
	case path.IsAbs(slash) || filepath.IsAbs(v) || filepath.VolumeName(v) != "":
		return errors.New("must be relative to the repository root")
	case clean == ".." || strings.HasPrefix(clean, "../"):
		return errors.New("must stay inside the repository")
	case clean == ".":
		return errors.New("must be a subdirectory of the repository")
	}
	return nil
}

// OneOf rejects a v that is not one of allowed, which must not be empty. Its
// message completes "<key>: ".
func OneOf(v string, allowed ...string) error {
	if slices.Contains(allowed, v) {
		return nil
	}
	quoted := make([]string, len(allowed))
	for i, a := range allowed {
		quoted[i] = fmt.Sprintf("%q", a)
	}
	list := strings.Join(quoted, ", ")
	if n := len(quoted); n > 1 {
		list = fmt.Sprintf("%s or %s", strings.Join(quoted[:n-1], ", "), quoted[n-1])
	}
	return fmt.Errorf("must be %s, not %q", list, v)
}

// Each joins the errors of check on every element of vs; nil when all pass.
func Each[T any](vs []T, check func(T) error) error {
	var errs []error
	for _, v := range vs {
		errs = append(errs, check(v))
	}
	return errors.Join(errs...)
}

// Elems is Each that reports each error at "key[<n>]", n counting from 1.
func Elems[T any](key string, vs []T, check func(T) error) error {
	var errs []error
	for i, v := range vs {
		errs = append(errs, Field(fmt.Sprintf("%s[%d]", key, i+1), check(v)))
	}
	return errors.Join(errs...)
}

// Field prefixes each error that err joins with key, as "key: <message>" or
// "key.<inner key>: <message>"; nil for a nil err.
func Field(key string, err error) error {
	if err == nil {
		return nil
	}
	var errs []error
	for _, leaf := range leaves(err) {
		if f, ok := leaf.(*fieldError); ok {
			errs = append(errs, &fieldError{path: fmt.Sprintf("%s.%s", key, f.path), err: f.err})
			continue
		}
		errs = append(errs, &fieldError{path: key, err: leaf})
	}
	return errors.Join(errs...)
}

func leaves(err error) []error {
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		return []error{err}
	}
	var out []error
	for _, e := range joined.Unwrap() {
		out = append(out, leaves(e)...)
	}
	return out
}
