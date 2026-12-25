package guard

import (
	"fmt"
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/core/branch"
	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/rules"
)

// Register adds the module's check to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r *composition.Registry) {
	s, m := r.Module(moduleName, defaultSettings(), (*moduleSettings).Validate)
	m.AddBranchCheck(s.Exemptions.Enabled, "exemptions", "The branch adds no exemption, changes no protected file and weakens no configured check.", func(repo *checks.Repo, changes []branch.Change) error {
		return warnExemptions(repo, changes, s.Exemptions)
	})
}

const moduleName = "guard"

func warnExemptions(repo *checks.Repo, changes []branch.Change, s exemptionSettings) error {
	r, err := newRule(s)
	if err != nil {
		return err
	}
	for _, c := range changes {
		if f, ok := r.judge(c); ok {
			repo.Warn(c.Path, f.line, rules.Cited(f.text, s.Cite))
		}
	}
	return nil
}

func newRule(s exemptionSettings) (*rule, error) {
	r := &rule{code: s.Code, protected: s.Protected}
	var err error
	for _, set := range []struct {
		patterns []string
		into     *[]*regexp.Regexp
	}{{s.Inline, &r.inline}, {s.Weakening, &r.weakening}, {s.SkipLists, &r.skipLists}} {
		if *set.into, err = rules.CompileAll(set.patterns); err != nil {
			return nil, err
		}
	}
	for _, c := range s.Config {
		cr := configRule{glob: c.Glob, lines: c.Compare == compareLines}
		if c.Protect != "" {
			if cr.protect, err = regexp.Compile(c.Protect); err != nil {
				return nil, fmt.Errorf("protect %q: %w", c.Protect, err)
			}
		}
		r.config = append(r.config, cr)
	}
	return r, nil
}

func defaultExemptionSettings() exemptionSettings {
	// wat ships no language patterns; the defaults protect only its own
	// configuration.
	return exemptionSettings{
		Enabled:   true,
		Code:      []string{},
		Inline:    []string{},
		Protected: []string{},
		Weakening: []string{`"enabled"\s*:\s*false`},
		SkipLists: []string{},
		Config: []configEntry{
			{Glob: ".wat.json", Compare: compareLines},
		},
	}
}

func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, Exemptions: defaultExemptionSettings()}
}
