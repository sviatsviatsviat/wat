package consent

import (
	"fmt"
	"regexp"
)

// GlobErrors returns an error for each glob of the setting key that GlobValid
// rejects. It returns none when every glob is valid.
func GlobErrors(key string, globs []string) []error {
	var errs []error
	for _, g := range globs {
		if !GlobValid(g) {
			errs = append(errs, fmt.Errorf("%s: bad glob %q", key, g))
		}
	}
	return errs
}

// PatternErrors returns an error for each pattern of the setting key that does
// not compile as RE2. It returns none when every pattern compiles.
func PatternErrors(key string, patterns []string) []error {
	var errs []error
	for _, p := range patterns {
		if _, err := regexp.Compile(p); err != nil {
			errs = append(errs, fmt.Errorf("%s: bad pattern %q: %w", key, p, err))
		}
	}
	return errs
}

// CompileAll compiles each pattern, in order. A guard calls it on settings
// that Validate accepted, so an error means the settings skipped Validate and
// the guard must fail, not match nothing.
func CompileAll(patterns []string) ([]*regexp.Regexp, error) {
	out := make([]*regexp.Regexp, 0, len(patterns))
	for _, p := range patterns {
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, fmt.Errorf("pattern %q: %w", p, err)
		}
		out = append(out, re)
	}
	return out, nil
}
