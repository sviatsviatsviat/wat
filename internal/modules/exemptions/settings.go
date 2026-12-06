package exemptions

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// The values of a config entry's compare key.
const (
	compareQuoted = "quoted"
	compareLines  = "lines"
)

// protectWat is the protect pattern of the entries for the hook commands that
// wat install writes.
const protectWat = "wat hook"

// settings are the hook settings of the exemptions module: the [hooks] table
// of .wat/exemptions.toml. Every pattern is a Go RE2 regular expression, so
// there is no lookaround, and every glob is read by consent.GlobMatch.
type settings struct {
	// Base is the branch whose merge base with HEAD the Stop scan measures from.
	// It is not empty.
	Base string `toml:"base" doc:"The branch the Stop scan compares the working tree with."`
	// Cite is text appended to the guard's reasons, such as a pointer to the
	// rule that asks for consent. Empty appends nothing.
	Cite string `toml:"cite" doc:"Text the guard's reasons end with, such as the repository rule that asks for consent. Empty adds nothing."`
	// Code lists globs of the source files whose inline exemptions count. Empty
	// means no file does.
	Code []string `toml:"code" doc:"Globs of source files whose inline exemptions count, such as \"*.ts\"."`
	// Inline lists RE2 patterns of an inline exemption: text in a code file
	// that switches a check off for some code. An empty list finds none.
	Inline []string `toml:"inline" doc:"RE2 patterns of an inline exemption in an added text, such as \"@ts-ignore\"."`
	// IgnoreFiles lists globs of the files whose every added line, other than
	// a blank line or a # comment, widens a skip list. Empty means no file.
	IgnoreFiles []string `toml:"ignore-files" doc:"Globs of files in which every added non-blank line that does not start with # widens a skip list, such as \".prettierignore\"."`
	// Weakening lists RE2 patterns of an added line in a config file that
	// weakens a check. An empty list finds none.
	Weakening []string `toml:"weakening" doc:"RE2 patterns of an added line in a config file that weakens a check."`
	// SkipLists lists RE2 patterns of a line in a config file that holds a
	// skip list. An empty list finds none.
	SkipLists []string `toml:"skip-lists" doc:"RE2 patterns of a line in a config file that holds a skip list, near which an added value counts."`
	// Config lists the files that configure checks. An empty list means no
	// file is a config file.
	Config []configEntry `toml:"config" doc:"Files that configure checks; repeatable. compare is \"quoted\" (the default) to compare quoted values or \"lines\" to compare trimmed non-blank lines. When protect (RE2) is set, only removed values that match it count."`
}

// configEntry is one [[hooks.config]] table: a file that configures checks.
type configEntry struct {
	// Glob matches the repository-relative path of the file. It is not empty.
	Glob string `toml:"glob"`
	// Compare is how the file's old and new text are compared for values that
	// went missing: compareQuoted compares quoted strings, compareLines
	// trimmed non-blank lines. Empty means compareQuoted.
	Compare string `toml:"compare,omitempty"`
	// Protect is an RE2 pattern that the removed values must match to count.
	// Empty counts every removed value, and the rule that flags an added
	// value near a skip list applies; a non-empty Protect switches that rule
	// off for the file.
	Protect string `toml:"protect,omitempty"`
}

// NewSettings returns the settings of the exemptions module at their
// defaults: they protect wat's own configuration and nothing else. It is the
// Settings function of the module.
func NewSettings() any {
	return &settings{
		Base:        "main",
		Weakening:   []string{`^enabled\s*=\s*false`},
		Code:        []string{},
		Inline:      []string{},
		IgnoreFiles: []string{},
		SkipLists:   []string{},
		Config: []configEntry{
			{Glob: ".wat/*.toml", Compare: compareLines},
			{Glob: ".claude/settings.json", Protect: protectWat},
			{Glob: ".github/hooks/wat.json", Protect: protectWat},
			{Glob: ".cursor/hooks.json", Protect: protectWat},
		},
	}
}

// Validate reports every setting the guard cannot use: a pattern that is not
// valid RE2, a glob that consent.GlobValid rejects, an empty base or config
// glob, or a compare other than "quoted" and "lines".
func (s *settings) Validate() error {
	var errs []error
	if s.Base == "" {
		errs = append(errs, errors.New("base must not be empty"))
	}
	errs = append(errs, globErrors("code", s.Code)...)
	errs = append(errs, globErrors("ignore-files", s.IgnoreFiles)...)
	errs = append(errs, patternErrors("inline", s.Inline)...)
	errs = append(errs, patternErrors("weakening", s.Weakening)...)
	errs = append(errs, patternErrors("skip-lists", s.SkipLists)...)
	for i, c := range s.Config {
		where := fmt.Sprintf("config[%d]", i+1)
		switch {
		case c.Glob == "":
			errs = append(errs, fmt.Errorf("%s: glob must not be empty", where))
		case !consent.GlobValid(c.Glob):
			errs = append(errs, fmt.Errorf("%s: bad glob %q", where, c.Glob))
		}
		if c.Compare != "" && c.Compare != compareQuoted && c.Compare != compareLines {
			errs = append(errs, fmt.Errorf("%s: compare must be %q or %q, not %q", where, compareQuoted, compareLines, c.Compare))
		}
		errs = append(errs, patternErrors(where+" protect", nonEmpty(c.Protect))...)
	}
	return errors.Join(errs...)
}

// nonEmpty returns the one-element list of p, or none when p is empty.
func nonEmpty(p string) []string {
	if p == "" {
		return nil
	}
	return []string{p}
}

// globErrors returns an error for each glob of the setting key that
// consent.GlobValid rejects.
func globErrors(key string, globs []string) []error {
	var errs []error
	for _, g := range globs {
		if !consent.GlobValid(g) {
			errs = append(errs, fmt.Errorf("%s: bad glob %q", key, g))
		}
	}
	return errs
}

// patternErrors returns an error for each pattern of the setting key that
// does not compile as RE2.
func patternErrors(key string, patterns []string) []error {
	var errs []error
	for _, p := range patterns {
		if _, err := regexp.Compile(p); err != nil {
			errs = append(errs, fmt.Errorf("%s: bad pattern %q: %w", key, p, err))
		}
	}
	return errs
}
