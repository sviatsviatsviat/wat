package exemptions

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/settings"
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
	IgnoreFiles []string      `json:"ignore-files"`
	Weakening   []string      `json:"weakening"`
	SkipLists   []string      `json:"skip-lists"`
	Config      []configEntry `json:"config"`
}

func (s *hookSettings) Validate() error {
	return errors.Join(
		settings.Field("base", settings.NotEmpty(s.Base)),
		settings.Field("code", settings.Each(s.Code, consent.GlobCheck)),
		settings.Field("inline", settings.Each(s.Inline, consent.PatternCheck)),
		settings.Field("ignore-files", settings.Each(s.IgnoreFiles, consent.GlobCheck)),
		settings.Field("weakening", settings.Each(s.Weakening, consent.PatternCheck)),
		settings.Field("skip-lists", settings.Each(s.SkipLists, consent.PatternCheck)),
		settings.Elems("config", s.Config, configEntry.validate),
	)
}
