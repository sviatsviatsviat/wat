package guard

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/core/settings"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/rules"
)

const (
	compareQuoted = "quoted"
	compareLines  = "lines"
)

type exemptionSettings struct {
	Enabled   bool          `json:"enabled"`
	Cite      string        `json:"cite"`
	Code      []string      `json:"code"`
	Inline    []string      `json:"inline"`
	Protected []string      `json:"protectedFiles"`
	Weakening []string      `json:"weakening"`
	SkipLists []string      `json:"skipLists"`
	Config    []configEntry `json:"config"`
}

func (s *exemptionSettings) Validate() error {
	return errors.Join(
		settings.Field("code", settings.Each(s.Code, rules.GlobCheck)),
		settings.Field("inline", settings.Each(s.Inline, rules.PatternCheck)),
		settings.Field("protectedFiles", settings.Each(s.Protected, rules.GlobCheck)),
		settings.Field("weakening", settings.Each(s.Weakening, rules.PatternCheck)),
		settings.Field("skipLists", settings.Each(s.SkipLists, rules.PatternCheck)),
		settings.Elems("config", s.Config, configEntry.validate),
	)
}
