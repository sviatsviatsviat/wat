package dependencies

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// settings are the hook settings of the dependencies module: the [hooks] table
// of .wat/dependencies.toml. Every pattern is a Go RE2 regular expression, so
// there is no lookaround, and every glob is read by consent.GlobMatch.
type settings struct {
	// Cite is text appended to the guard's reasons, such as a pointer to the
	// rule that asks for approval. Empty appends nothing.
	Cite string `toml:"cite" doc:"Text the guard's reasons end with, such as the repository rule that asks for approval. Empty adds nothing."`
	// Commands lists RE2 patterns of a shell command that adds a dependency.
	// An empty list finds none.
	Commands []string `toml:"commands" doc:"RE2 patterns of a shell command that adds a dependency."`
	// Manifest lists the files that declare dependencies. An empty list means
	// no file is a manifest.
	Manifest []manifestEntry `toml:"manifest" doc:"Files that declare dependencies; repeatable. Set exactly one of json-keys (the top-level objects whose keys are dependencies) and line (an RE2 pattern read line by line whose first group names a dependency)."`
}

// manifestEntry is one [[hooks.manifest]] table: a file that declares
// dependencies and how to read their names.
type manifestEntry struct {
	// Glob matches the repository-relative path of the file. It is not empty.
	Glob string `toml:"glob"`
	// JSONKeys names the top-level objects of a JSON file whose keys are
	// dependency names. It is empty when Line is set.
	JSONKeys []string `toml:"json-keys,omitempty"`
	// Line is an RE2 pattern applied to each line of the file, whose first
	// group is a dependency name. It is empty when JSONKeys is set.
	Line string `toml:"line,omitempty"`
}

// NewSettings returns the settings of the dependencies module at their
// defaults: empty, so the guard has no opinion until a repository names its
// commands and manifests. It is the Settings function of the module.
func NewSettings() any {
	return &settings{Commands: []string{}, Manifest: []manifestEntry{}}
}

// Validate reports every setting the guard cannot use: a command or line
// pattern that is not valid RE2, a line pattern without a group, a glob that
// consent.GlobValid rejects, an empty manifest glob, or a manifest that sets
// both or neither of json-keys and line.
func (s *settings) Validate() error {
	errs := consent.PatternErrors("commands", s.Commands)
	for i, m := range s.Manifest {
		where := fmt.Sprintf("manifest[%d]", i+1)
		switch {
		case m.Glob == "":
			errs = append(errs, fmt.Errorf("%s: glob must not be empty", where))
		case !consent.GlobValid(m.Glob):
			errs = append(errs, fmt.Errorf("%s: bad glob %q", where, m.Glob))
		}
		switch {
		case len(m.JSONKeys) > 0 && m.Line != "":
			errs = append(errs, fmt.Errorf("%s: set json-keys or line, not both", where))
		case len(m.JSONKeys) == 0 && m.Line == "":
			errs = append(errs, fmt.Errorf("%s: set json-keys or line", where))
		case m.Line != "":
			errs = append(errs, lineErrors(where, m.Line)...)
		}
	}
	return errors.Join(errs...)
}

// lineErrors returns the problems of the line pattern of the manifest at
// where: it does not compile, or it has no group to name a dependency.
func lineErrors(where, line string) []error {
	re, err := regexp.Compile(line)
	switch {
	case err != nil:
		return []error{fmt.Errorf("%s line: bad pattern %q: %w", where, line, err)}
	case re.NumSubexp() == 0:
		return []error{fmt.Errorf("%s line: pattern %q has no group to name a dependency", where, line)}
	}
	return nil
}
