package dependencies

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

var noFileRedirect = regexp.MustCompile(`(^|\s)(\d*|&)(>&\d+|>>?\s*/dev/null)(\s|$|[;&|)])`)

type rule struct {
	commands  []*regexp.Regexp
	manifests []manifest
}

func (r *rule) empty() bool {
	return len(r.commands) == 0 && len(r.manifests) == 0
}

func (r *rule) command(command string) string {
	// A redirection that creates no file is removed first, so that 2>&1 does not
	// read as a package name. RE2 has no lookahead, so the replacement puts the
	// character that follows it back.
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

func (r *rule) manifestFor(path string) (manifest, bool) {
	for _, m := range r.manifests {
		if consent.GlobMatch(m.glob, path) {
			return m, true
		}
	}
	return manifest{}, false
}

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
