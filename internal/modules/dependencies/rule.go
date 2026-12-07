package dependencies

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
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

// addition returns why the tool call e adds a dependency, or "" when it adds
// none or is not a call the rule judges. A rule that can find nothing reads
// no file.
func (r *rule) addition(read consent.ReadFunc, root string, e pretool.Event) (string, error) {
	if r.empty() {
		return "", nil
	}
	call, err := consent.CallOf(read, root, e)
	switch {
	case err != nil || call == nil:
		return "", err
	case call.Tool == tools.ToolBash:
		return r.command(call.Command), nil
	}
	return r.manifestGain(read, root, call)
}

// manifestGain returns why the Edit or Write call adds a dependency to a
// manifest, or "" when the file is not one or the call adds none. It reads the
// current file to apply an Edit that carries an old and a new string, which
// replaces the first occurrence of the old string, as an agent's edit tool
// does.
func (r *rule) manifestGain(read consent.ReadFunc, root string, call *consent.Call) (string, error) {
	m, ok := r.manifestFor(call.Path)
	if !ok {
		return "", nil
	}
	current := call.Removed
	next := call.Added
	if call.Tool == tools.ToolEdit {
		var err error
		if current, err = read(root, call.Path); err != nil {
			return "", fmt.Errorf("read %s: %w", call.Path, err)
		}
		// An edit that carries the content of the whole file has the current
		// file as its removed text, and its added text is the new file.
		if call.Removed != current {
			next = strings.Replace(current, call.Removed, call.Added, 1)
		}
	}
	return m.gain(call.Path, current, next), nil
}
