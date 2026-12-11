package dependencies

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// settings are the hook settings of the dependencies module: its "hooks"
// object in .wat.json. Every pattern is a Go RE2 regular expression, so there
// is no lookaround, and every glob is read by consent.GlobMatch.
type settings struct {
	// Cite is text appended to the guard's reasons, such as a pointer to the
	// rule that asks for approval. Empty appends nothing.
	Cite string `json:"cite"`
	// Commands lists RE2 patterns of a shell command that adds a dependency.
	// An empty list finds none.
	Commands []string `json:"commands"`
	// Manifest lists the files that declare dependencies. An empty list means
	// no file is a manifest.
	Manifest []manifestEntry `json:"manifest"`
}

// Validate rejects a pattern that is not RE2 and an invalid manifest entry.
func (s *settings) Validate() error {
	return errors.Join(
		setting.Field("commands", setting.Each(s.Commands, consent.PatternCheck)),
		setting.Elems("manifest", s.Manifest, manifestEntry.validate),
	)
}
