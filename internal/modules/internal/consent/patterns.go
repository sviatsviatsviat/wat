package consent

import (
	"fmt"
	"regexp"
)

// GlobCheck is the check of a setting that lists globs: it rejects a glob that
// GlobValid rejects.
func GlobCheck(glob string) error {
	if !GlobValid(glob) {
		return fmt.Errorf("bad glob %q", glob)
	}
	return nil
}

// PatternCheck is the check of a setting that lists regular expressions: it
// rejects a pattern that does not compile as RE2.
func PatternCheck(pattern string) error {
	if _, err := regexp.Compile(pattern); err != nil {
		return fmt.Errorf("bad pattern %q: %w", pattern, err)
	}
	return nil
}

// CompileAll compiles each pattern, in order. A guard calls it on settings
// that were loaded from .wat.json, whose Validate checked each pattern with
// PatternCheck, so an error means the settings were not validated and the guard
// must fail, not match nothing.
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
