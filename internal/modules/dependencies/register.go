package dependencies

import (
	"fmt"
	"regexp"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/core/branch"
	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/rules"
)

// Register adds the module's check to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r *composition.Registry) {
	s, m := r.Module(moduleName, defaultSettings(), (*moduleSettings).Validate)
	m.AddBranchCheck(s.Added.Enabled, "added", "The branch adds no dependency to a manifest.", func(repo *checks.Repo, changes []branch.Change) error {
		return warnAdded(repo, changes, s.Added)
	})
}

const moduleName = "dependencies"

func warnAdded(repo *checks.Repo, changes []branch.Change, s addedSettings) error {
	manifests, err := newManifests(s.Manifest)
	if err != nil {
		return err
	}
	for _, c := range changes {
		i := slices.IndexFunc(manifests, func(m manifest) bool { return rules.GlobMatch(m.glob, c.Path) })
		if i < 0 {
			continue
		}
		added, err := manifests[i].added(c)
		if err != nil {
			return fmt.Errorf("%q: %w", c.Path, err)
		}
		for _, d := range added {
			repo.Warn(c.Path, d.line, rules.Cited(fmt.Sprintf("adds the dependency %q, which the project may not need", d.name), s.Cite))
		}
	}
	return nil
}

func newManifests(entries []manifestEntry) ([]manifest, error) {
	var out []manifest
	for _, e := range entries {
		m := manifest{glob: e.Glob, keys: e.JSONKeys}
		if e.Line != "" {
			var err error
			if m.line, err = regexp.Compile(e.Line); err != nil {
				return nil, fmt.Errorf("line %q: %w", e.Line, err)
			}
		}
		out = append(out, m)
	}
	return out, nil
}

func defaultAddedSettings() addedSettings {
	// wat ships no ecosystem patterns: until a repository names its manifests,
	// the check reports nothing.
	return addedSettings{Enabled: true, Manifest: []manifestEntry{}}
}

func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, Added: defaultAddedSettings()}
}
