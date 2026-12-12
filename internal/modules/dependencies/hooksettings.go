package dependencies

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

type hookSettings struct {
	Cite     string          `json:"cite"`
	Commands []string        `json:"commands"`
	Manifest []manifestEntry `json:"manifest"`
}

func (s *hookSettings) Validate() error {
	return errors.Join(
		settings.Field("commands", settings.Each(s.Commands, consent.PatternCheck)),
		settings.Elems("manifest", s.Manifest, manifestEntry.validate),
	)
}
