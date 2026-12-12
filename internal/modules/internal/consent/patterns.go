package consent

import (
	"fmt"
	"regexp"
)

// GlobCheck is the check of a setting that lists globs: it rejects a glob
// unless every slash-separated segment is "**" or a valid path.Match pattern.
func GlobCheck(glob string) error {
	if !globValid(glob) {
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

// CompileAll compiles patterns already checked by PatternCheck, so an error
// means unvalidated settings and the guard must fail, not match nothing.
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
