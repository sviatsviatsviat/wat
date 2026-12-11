package settings

import (
	"errors"
	"fmt"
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

// Each applies check to every element of vs and joins the errors, so that each
// failing element is reported. It returns nil when every element passes.
func Each[T any](vs []T, check func(T) error) error {
	var errs []error
	for _, v := range vs {
		errs = append(errs, check(v))
	}
	return errors.Join(errs...)
}

// Elems applies check to every element of vs, the array of tables named key,
// and names the failing element in each error as "key[<n>]", counting from 1.
// An error that check names a key of the element with is reported at that
// key, as "key[<n>].<key>". It returns nil when every element passes.
func Elems[T any](key string, vs []T, check func(T) error) error {
	var errs []error
	for i, v := range vs {
		errs = append(errs, Field(fmt.Sprintf("%s[%d]", key, i+1), check(v)))
	}
	return errors.Join(errs...)
}

// Field reports err at key, the name of a key of the settings: each error that
// err joins is reported on its own, as "key: <message>", and one that Field
// already named a key of its own with is reported at "key.<that key>". It
// returns nil for a nil err. A settings struct's Validate names its keys with
// it, and Decode, through Config.BindSettings, then names the module.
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

// leaves returns the errors that err joins, recursively, or err itself.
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
