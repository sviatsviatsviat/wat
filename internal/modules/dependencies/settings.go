package dependencies

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// settings are the hook settings of the dependencies module: the [hooks] table
// of .wat/dependencies.toml. Every pattern is a Go RE2 regular expression, so
// there is no lookaround, and every glob is read by consent.GlobMatch.
type settings struct {
	// Cite is text appended to the guard's reasons, such as a pointer to the
	// rule that asks for approval. Empty appends nothing.
	Cite string
	// Commands lists RE2 patterns of a shell command that adds a dependency.
	// An empty list finds none.
	Commands []string
	// Manifest lists the files that declare dependencies. An empty list means
	// no file is a manifest.
	Manifest []manifestEntry
}

// manifestEntry is one [[hooks.manifest]] table: a file that declares
// dependencies and how to read their names.
type manifestEntry struct {
	// Glob matches the repository-relative path of the file. It is not empty.
	Glob string
	// JSONKeys names the top-level objects of a JSON file whose keys are
	// dependency names. It is empty when Line is set.
	JSONKeys []string
	// Line is an RE2 pattern applied to each line of the file, whose first
	// group is a dependency name. It is empty when JSONKeys is set.
	Line string
}

// NewSettings returns the settings of the dependencies module at their
// defaults: empty, so the guard has no opinion until a repository names its
// commands and manifests. It is the Settings function of the module.
func NewSettings() setting.Settings { return setting.New[settings]() }

// Bind declares the keys of the module's [hooks] table.
func (s *settings) Bind(b *setting.Binder) {
	b.String("cite", &s.Cite, "", "Text the guard's reasons end with, such as the repository rule that asks for approval. Empty adds nothing.")
	b.Strings("commands", &s.Commands, []string{}, "RE2 patterns of a shell command that adds a dependency.", consent.PatternCheck)
	setting.Tables(b, "manifest", &s.Manifest, []manifestEntry{}, "Files that declare dependencies; repeatable. Set exactly one of json-keys (the top-level objects whose keys are dependencies) and line (an RE2 pattern read line by line whose first group names a dependency).", bindManifestEntry)
}

// bindManifestEntry declares the keys of one [[hooks.manifest]] table, and the
// rule that it sets exactly one of json-keys and line.
func bindManifestEntry(b *setting.Binder, m *manifestEntry) {
	b.String("glob", &m.Glob, "", "", setting.NotEmpty, consent.GlobCheck)
	b.Strings("json-keys", &m.JSONKeys, nil, "")
	b.String("line", &m.Line, "", "", checkLine)
	b.Check(func() error {
		switch {
		case len(m.JSONKeys) > 0 && m.Line != "":
			return errors.New("set json-keys or line, not both")
		case len(m.JSONKeys) == 0 && m.Line == "":
			return errors.New("set json-keys or line")
		}
		return nil
	})
}

// checkLine rejects a line pattern that does not compile or has no group to
// name a dependency. The empty pattern is the unset key.
func checkLine(line string) error {
	if line == "" {
		return nil
	}
	re, err := regexp.Compile(line)
	switch {
	case err != nil:
		return fmt.Errorf("bad pattern %q: %w", line, err)
	case re.NumSubexp() == 0:
		return fmt.Errorf("pattern %q has no group to name a dependency", line)
	}
	return nil
}
