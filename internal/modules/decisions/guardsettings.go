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
		Module:   moduleName,
		Header:   fmt.Sprintf("Decision check: since %s, this branch changed accepted decision records:", s.Base),
		Base:     s.Base,
		Cite:     s.Cite,
		Findings: s.findings,
	}
}

func (s *guardSettings) findings(changes []branch.Change) []string {
	var out []string
	for _, c := range changes {
		if c.OldExists && s.isRecord(c.Path) {
			out = append(out, "a change to the accepted decision record "+c.Path)
		}
	}
	return out
}
