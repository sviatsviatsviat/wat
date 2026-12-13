package dependencies

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/core/settings"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

type manifestEntry struct {
	Glob     string   `json:"glob"`
	JSONKeys []string `json:"jsonKeys,omitzero"`
	Line     string   `json:"line,omitzero"`
}

func (m manifestEntry) validate() error {
	var both error
	switch {
	case len(m.JSONKeys) > 0 && m.Line != "":
		both = errors.New("set jsonKeys or line, not both")
	case len(m.JSONKeys) == 0 && m.Line == "":
		both = errors.New("set jsonKeys or line")
	}
	return errors.Join(
		settings.Field("glob", settings.NotEmpty(m.Glob)),
		settings.Field("glob", consent.GlobCheck(m.Glob)),
		settings.Field("line", checkLine(m.Line)),
		both,
	)
}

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
