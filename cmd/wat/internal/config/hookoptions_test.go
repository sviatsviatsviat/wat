package config

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// hookOptions are the hook settings of the docs module of the tests: a scalar,
// an array and an array of tables.
type hookOptions struct {
	Base    string      `json:"base"`
	Globs   []string    `json:"globs"`
	Entries []hookEntry `json:"entries"`
}

// mainBranch is the default base of the hook options.
const mainBranch = "main"

func defaultHookOptions() hookOptions {
	return hookOptions{
		Base:    mainBranch,
		Globs:   []string{"a"},
		Entries: []hookEntry{{Glob: "x", Mode: "lines"}, {Glob: "y"}},
	}
}

// Validate rejects an empty base and an entry without a glob.
func (o hookOptions) Validate() error {
	return errors.Join(
		setting.Field("base", setting.NotEmpty(o.Base)),
		setting.Elems("entries", o.Entries, func(e hookEntry) error {
			return setting.Field("glob", setting.NotEmpty(e.Glob))
		}),
	)
}
