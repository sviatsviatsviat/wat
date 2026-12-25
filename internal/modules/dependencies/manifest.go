package dependencies

import (
	"regexp"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/branch"
)

type manifest struct {
	glob string
	keys []string
	line *regexp.Regexp
}

func (m manifest) added(c branch.Change) ([]dependency, error) {
	if !c.NewExists {
		return nil, nil
	}
	now, err := m.dependencies(c.New)
	if err != nil {
		return nil, err
	}
	// A manifest that is new, or that the branch repaired, had no dependency that
	// could be read: each one it has now is reported.
	was, _ := m.dependencies(c.Old)
	var added []dependency
	for _, d := range now {
		same := func(other dependency) bool { return other.name == d.name }
		if !slices.ContainsFunc(was, same) && !slices.ContainsFunc(added, same) {
			added = append(added, d)
		}
	}
	return added, nil
}

func (m manifest) dependencies(text string) ([]dependency, error) {
	if m.line == nil {
		return jsonDependencies(text, m.keys)
	}
	var found []dependency
	for i, line := range strings.Split(text, "\n") {
		if g := m.line.FindStringSubmatch(line); len(g) > 1 && g[1] != "" {
			found = append(found, dependency{name: g[1], line: i + 1})
		}
	}
	return found, nil
}
