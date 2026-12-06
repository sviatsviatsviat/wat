package dependencies

import (
	"context"
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// Hooks returns the hooks of the dependencies module: the PreTool hook. It
// reads its rule from the settings of the module (NewSettings).
func Hooks() []common.Hook {
	return []common.Hook{pretool.Hook{Run: preToolRun(consent.ReadFile)}}
}

// preToolRun returns the Run of the PreTool hook: it asks the user before a
// Bash command or an Edit or Write that adds a dependency. Other tools, files
// outside the repository, files that are not manifests and calls the rule
// finds nothing in get no opinion. read supplies the current text of a
// manifest that a call changes.
func preToolRun(read consent.ReadFunc) pretool.Run {
	return func(_ context.Context, env common.Env, e pretool.Event) (*pretool.Result, error) {
		return ask(env, func(r *rule) (string, error) { return r.addition(read, env.Root(), e) })
	}
}

// ask returns the Ask result that words what judge finds in the rule of env,
// or nil when it finds nothing.
func ask(env common.Env, judge func(*rule) (string, error)) (*pretool.Result, error) {
	s, r, err := consent.RuleOf(env, newRule)
	if err != nil {
		return nil, err
	}
	why, err := judge(r)
	if why == "" || err != nil {
		return nil, err
	}
	return pretool.Ask(consent.Reason("Dependency guard: "+why+". A new dependency needs the user's approval.", s.Cite)), nil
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
