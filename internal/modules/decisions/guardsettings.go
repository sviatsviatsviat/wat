package decisions

import (
	"errors"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// guardSettings are the hook settings of the decisions module: its "hooks"
// object in .wat.json. They are independent of the settings of the records
// check.
type guardSettings struct {
	// Base is the branch whose records are accepted, and whose merge base with
	// HEAD the Stop scan measures from. It is not empty.
	Base string `json:"base"`
	// Records lists the globs, read by consent.GlobMatch, of the files that are
	// decision records. Empty switches the guard off: it has no opinion and
	// runs no git.
	Records []string `json:"records"`
	// Cite is text appended to the guard's reasons, such as a pointer to the
	// rule that asks for consent. Empty appends nothing.
	Cite string `json:"cite"`
}

// Validate rejects an empty base and a bad glob.
func (s *guardSettings) Validate() error {
	return errors.Join(
		settings.Field("base", settings.NotEmpty(s.Base)),
		settings.Field("records", settings.Each(s.Records, consent.GlobCheck)),
	)
}

// isRecord reports whether the slash-separated path, relative to the
// repository root, is a decision record.
func (s *guardSettings) isRecord(path string) bool {
	for _, g := range s.Records {
		if consent.GlobMatch(g, path) {
			return true
		}
	}
	return false
}

// scan returns the Scan of the settings, which list a record.
func (s *guardSettings) scan() *consent.Scan {
	return &consent.Scan{
		Module:   moduleName,
		Header:   fmt.Sprintf("Decision check: since %s, this branch changed accepted decision records:", s.Base),
		Base:     s.Base,
		Cite:     s.Cite,
		Findings: s.findings,
	}
}

// findings returns a finding for each change to a decision record that the
// merge base had: a record the branch added is not yet accepted.
func (s *guardSettings) findings(changes []branch.Change) []string {
	var out []string
	for _, c := range changes {
		if c.OldExists && s.isRecord(c.Path) {
			out = append(out, "a change to the accepted decision record "+c.Path)
		}
	}
	return out
}
