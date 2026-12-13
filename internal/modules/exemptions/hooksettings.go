package exemptions

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/core/settings"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

const (
	compareQuoted = "quoted"
	compareLines  = "lines"
)

type hookSettings struct {
	Base        string        `json:"base"`
	Cite        string        `json:"cite"`
	Code        []string      `json:"code"`
	Inline      []string      `json:"inline"`
	IgnoreFiles []string      `json:"ignoreFiles"`
	Weakening   []string      `json:"weakening"`
	SkipLists   []string      `json:"skipLists"`
	Config      []configEntry `json:"config"`
}

func (s *hookSettings) Validate() error {
	return errors.Join(
		settings.Field("base", settings.NotEmpty(s.Base)),
		settings.Field("code", settings.Each(s.Code, consent.GlobCheck)),
		settings.Field("inline", settings.Each(s.Inline, consent.PatternCheck)),
		settings.Field("ignoreFiles", settings.Each(s.IgnoreFiles, consent.GlobCheck)),
		settings.Field("weakening", settings.Each(s.Weakening, consent.PatternCheck)),
		settings.Field("skipLists", settings.Each(s.SkipLists, consent.PatternCheck)),
		settings.Elems("config", s.Config, configEntry.validate),
	)
}
