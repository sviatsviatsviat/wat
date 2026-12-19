package decisions

import (
	"errors"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/core/settings"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

type guardSettings struct {
	Base    string   `json:"base"`
	Records []string `json:"records"`
	Cite    string   `json:"cite"`
}

func (s *guardSettings) Validate() error {
	return errors.Join(
		settings.Field("base", settings.NotEmpty(s.Base)),
		settings.Field("records", settings.Each(s.Records, consent.GlobCheck)),
	)
}

func (s *guardSettings) isRecord(path string) bool {
	for _, g := range s.Records {
		if consent.GlobMatch(g, path) {
			return true
		}
	}
	return false
}

func (s *guardSettings) scan() *consent.Scan {
	return &consent.Scan{
		Record:   moduleName,
		Header:   fmt.Sprintf("Decision check: since %s, this branch changed accepted decision records:", s.Base),
		Base:     s.Base,
		NoBase:   fmt.Sprintf("the %s guard compares with the branch %q, which does not exist; set hooks.base of the %s module in .wat.json", moduleName, s.Base, moduleName),
		Cite:     s.Cite,
		Findings: s.findings,
	}
}

func (s *guardSettings) findings(changes []branch.Change) []consent.Finding {
	var out []consent.Finding
	for _, c := range changes {
		if c.OldExists && s.isRecord(c.Path) {
			text := "a change to the accepted decision record " + c.Path
			out = append(out, consent.Finding{Text: text, Key: text})
		}
	}
	return out
}
