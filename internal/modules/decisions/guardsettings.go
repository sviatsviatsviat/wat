package decisions

import (
	"errors"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// guardSettings are the hook settings of the decisions module: the [hooks]
// table of .wat/decisions.toml. They are independent of the options of the
// records check.
type guardSettings struct {
	// Base is the branch whose records are accepted, and whose merge base with
	// HEAD the Stop scan measures from. It is not empty.
	Base string `toml:"base" doc:"The branch whose decision records are accepted."`
	// Records lists the globs, read by consent.GlobMatch, of the files that are
	// decision records. Empty switches the guard off: it has no opinion and
	// runs no git.
	Records []string `toml:"records" doc:"Globs of the decision records; empty switches the guard off."`
	// Cite is text appended to the guard's reasons, such as a pointer to the
	// rule that asks for consent. Empty appends nothing.
	Cite string `toml:"cite" doc:"Text the guard's reasons end with, such as the repository rule that asks for consent. Empty adds nothing."`
}

// NewSettings returns the settings of the decisions module at their defaults:
// the records of docs/decisions that the main branch holds. It is the
// Settings function of the module.
func NewSettings() any {
	return &guardSettings{Base: "main", Records: []string{defaultDir + "/*.md"}}
}

// Validate reports every setting the guard cannot use: an empty base or a
// glob that consent.GlobValid rejects.
func (s *guardSettings) Validate() error {
	var errs []error
	if s.Base == "" {
		errs = append(errs, errors.New("base must not be empty"))
	}
	for _, g := range s.Records {
		if !consent.GlobValid(g) {
			errs = append(errs, fmt.Errorf("records: bad glob %q", g))
		}
	}
	return errors.Join(errs...)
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

// settingsOf returns the module's hook settings in env, or an error when the
// environment holds another type.
func settingsOf(env common.Env) (*guardSettings, error) {
	s, ok := env.Settings().(*guardSettings)
	if !ok {
		return nil, fmt.Errorf("settings are %T, want *guardSettings", env.Settings())
	}
	return s, nil
}
