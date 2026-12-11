package exemptions

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// configEntry is one element of the config setting: a file that configures
// checks.
type configEntry struct {
	// Glob matches the repository-relative path of the file. It is not empty.
	Glob string `json:"glob"`
	// Compare is how the file's old and new text are compared for values that
	// went missing: compareQuoted compares quoted strings, compareLines
	// trimmed non-blank lines. Empty means compareQuoted.
	Compare string `json:"compare,omitzero"`
	// Protect is an RE2 pattern that the removed values must match to count.
	// Empty counts every removed value, and the rule that flags an added
	// value near a skip list applies; a non-empty Protect switches that rule
	// off for the file.
	Protect string `json:"protect,omitzero"`
}

// validate rejects an empty or bad glob, a compare other than "quoted", "lines"
// and the empty default, and a protect that is not RE2.
func (e configEntry) validate() error {
	var compare error
	if e.Compare != "" {
		compare = settings.OneOf(e.Compare, compareQuoted, compareLines)
	}
	return errors.Join(
		settings.Field("glob", settings.NotEmpty(e.Glob)),
		settings.Field("glob", consent.GlobCheck(e.Glob)),
		settings.Field("compare", compare),
		settings.Field("protect", consent.PatternCheck(e.Protect)),
	)
}
