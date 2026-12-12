package exemptions

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

type configEntry struct {
	Glob    string `json:"glob"`
	Compare string `json:"compare,omitzero"`
	Protect string `json:"protect,omitzero"`
}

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
