package dependencies

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// manifestEntry is one element of the manifest setting: a file that declares
// dependencies and how to read their names.
type manifestEntry struct {
	// Glob matches the repository-relative path of the file. It is not empty.
	Glob string `json:"glob"`
	// JSONKeys names the top-level objects of a JSON file whose keys are
	// dependency names. It is empty when Line is set.
	JSONKeys []string `json:"json-keys,omitzero"`
	// Line is an RE2 pattern applied to each line of the file, whose first
	// group is a dependency name. It is empty when JSONKeys is set.
	Line string `json:"line,omitzero"`
}

// validate rejects an empty or bad glob, a line that does not compile or has
// no group to name a dependency, and an entry that sets both or neither of
// json-keys and line.
func (m manifestEntry) validate() error {
	var both error
	switch {
	case len(m.JSONKeys) > 0 && m.Line != "":
		both = errors.New("set json-keys or line, not both")
	case len(m.JSONKeys) == 0 && m.Line == "":
		both = errors.New("set json-keys or line")
	}
	return errors.Join(
		settings.Field("glob", settings.NotEmpty(m.Glob)),
		settings.Field("glob", consent.GlobCheck(m.Glob)),
		settings.Field("line", checkLine(m.Line)),
		both,
	)
}

// checkLine rejects a line pattern that does not compile or has no group to
// name a dependency. The empty pattern is the unset key.
func checkLine(line string) error {
	if line == "" {
		return nil
	}
	re, err := regexp.Compile(line)
	switch {
	case err != nil:
		return fmt.Errorf("bad pattern %q: %w", line, err)
	case re.NumSubexp() == 0:
		return fmt.Errorf("pattern %q has no group to name a dependency", line)
	}
	return nil
}
