package dependencies

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// noFileRedirect matches a redirection that creates no file: a descriptor
// duplication such as 2>&1 or >&2, or output sent to /dev/null. It ends with
// the character that follows it, which the replacement puts back, because RE2
// has no lookahead.
var noFileRedirect = regexp.MustCompile(`(^|\s)(\d*|&)(>&\d+|>>?\s*/dev/null)(\s|$|[;&|)])`)

// rule is the compiled form of settings: what counts as adding a dependency.
type rule struct {
	commands  []*regexp.Regexp
	manifests []manifest
}

// manifest is a compiled manifestEntry.
type manifest struct {
	glob string
	// keys holds the top-level JSON objects whose keys are dependencies; it is
	// empty when line is set.
	keys []string
	// line is nil when keys is set.
	line *regexp.Regexp
}

// newRule compiles s, whose patterns the checks of its Bind accepted when
// setting.Read loaded it. It fails for a pattern that is not RE2, so settings
// that were not read through Bind are an error, not a rule that quietly
// matches nothing.
func newRule(s *settings) (*rule, error) {
	commands, err := consent.CompileAll(s.Commands)
	if err != nil {
		return nil, err
	}
	r := &rule{commands: commands}
	for _, e := range s.Manifest {
		m := manifest{glob: e.Glob, keys: e.JSONKeys}
		if e.Line != "" {
			if m.line, err = regexp.Compile(e.Line); err != nil {
				return nil, fmt.Errorf("line %q: %w", e.Line, err)
			}
		}
		r.manifests = append(r.manifests, m)
	}
	return r, nil
}

// empty reports whether the rule can never find anything. The guard then has
// no opinion and reads no file.
func (r *rule) empty() bool {
	return len(r.commands) == 0 && len(r.manifests) == 0
}

// command returns why the shell command may add a dependency, or "" when it
// does not. Redirections that create no file are removed before the patterns
// run, so that 2>&1 does not read as a package name.
func (r *rule) command(command string) string {
	stripped := command
	for prev := ""; prev != stripped; {
		prev, stripped = stripped, noFileRedirect.ReplaceAllString(stripped, " $4")
	}
	for _, re := range r.commands {
		if re.MatchString(stripped) {
			return "the command may add a dependency: " + command
		}
	}
	return ""
}

// manifestFor returns the manifest that names the file at path, a
// slash-separated path relative to the repository root, and whether there is
// one. The first matching manifest wins.
func (r *rule) manifestFor(path string) (manifest, bool) {
	for _, m := range r.manifests {
		if consent.GlobMatch(m.glob, path) {
			return m, true
		}
	}
	return manifest{}, false
}

// gain returns why replacing the text before of the file at path with after
// adds a dependency, or "" when it adds none or when either text does not
// parse, which leaves the guard without an opinion.
func (m manifest) gain(path, before, after string) string {
	was, ok := m.names(before)
	if !ok {
		return ""
	}
	now, ok := m.names(after)
	if !ok {
		return ""
	}
	var added []string
	for _, name := range now {
		if !slices.Contains(was, name) {
			added = append(added, name)
		}
	}
	if len(added) == 0 {
		return ""
	}
	return fmt.Sprintf("%s gains %s", path, strings.Join(added, ", "))
}

// names returns the sorted, distinct dependency names the text of the file
// declares, and false when the text of a JSON manifest does not parse.
func (m manifest) names(text string) ([]string, bool) {
	var found []string
	if m.line != nil {
		for line := range strings.SplitSeq(text, "\n") {
			if g := m.line.FindStringSubmatch(line); len(g) > 1 && g[1] != "" {
				found = append(found, g[1])
			}
		}
	} else {
		var top map[string]json.RawMessage
		if err := json.Unmarshal([]byte(text), &top); err != nil || top == nil {
			return nil, false
		}
		for _, key := range m.keys {
			// A field that is missing or is not an object declares nothing.
			var deps map[string]json.RawMessage
			if json.Unmarshal(top[key], &deps) == nil {
				for name := range deps {
					found = append(found, name)
				}
			}
		}
	}
	slices.Sort(found)
	return slices.Compact(found), true
}
