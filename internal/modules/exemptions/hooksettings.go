package exemptions

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// The values of a config entry's compare key.
const (
	compareQuoted = "quoted"
	compareLines  = "lines"
)

// hookSettings are the hook settings of the exemptions module: its "hooks" object
// in .wat.json. Every pattern is a Go RE2 regular expression, so there is no
// lookaround, and every glob is read by consent.GlobMatch.
type hookSettings struct {
	// Base is the branch whose merge base with HEAD the Stop scan measures from.
	// It is not empty.
	Base string `json:"base"`
	// Cite is text appended to the guard's reasons, such as a pointer to the
	// rule that asks for consent. Empty appends nothing.
	Cite string `json:"cite"`
	// Code lists globs of the source files whose inline exemptions count. Empty
	// means no file does.
	Code []string `json:"code"`
	// Inline lists RE2 patterns of an inline exemption: text in a code file
	// that switches a check off for some code. An empty list finds none.
	Inline []string `json:"inline"`
	// IgnoreFiles lists globs of the files whose every added line, other than
	// a blank line or a # comment, widens a skip list. Empty means no file.
	IgnoreFiles []string `json:"ignore-files"`
	// Weakening lists RE2 patterns of an added line in a config file that
	// weakens a check. An empty list finds none.
	Weakening []string `json:"weakening"`
	// SkipLists lists RE2 patterns of a line in a config file that holds a
	// skip list. An empty list finds none.
	SkipLists []string `json:"skip-lists"`
	// Config lists the files that configure checks. An empty list means no
	// file is a config file.
	Config []configEntry `json:"config"`
}

// Validate rejects an empty base, a bad glob, a pattern that is not RE2 and an
// invalid config entry.
func (s *hookSettings) Validate() error {
	return errors.Join(
		settings.Field("base", settings.NotEmpty(s.Base)),
		settings.Field("code", settings.Each(s.Code, consent.GlobCheck)),
		settings.Field("inline", settings.Each(s.Inline, consent.PatternCheck)),
		settings.Field("ignore-files", settings.Each(s.IgnoreFiles, consent.GlobCheck)),
		settings.Field("weakening", settings.Each(s.Weakening, consent.PatternCheck)),
		settings.Field("skip-lists", settings.Each(s.SkipLists, consent.PatternCheck)),
		settings.Elems("config", s.Config, configEntry.validate),
	)
}
