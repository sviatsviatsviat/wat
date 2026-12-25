package dependencies

import "github.com/sviatsviatsviat/wat/internal/core/settings"

type addedSettings struct {
	Enabled  bool            `json:"enabled"`
	Cite     string          `json:"cite"`
	Manifest []manifestEntry `json:"manifest"`
}

func (s *addedSettings) Validate() error {
	return settings.Elems("manifest", s.Manifest, manifestEntry.validate)
}
