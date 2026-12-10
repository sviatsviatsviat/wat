package dependencies

import (
	"context"
	"fmt"
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// preToolRun returns the Run of the PreTool hook: it asks the user before a
// Bash command or an Edit or Write that adds a dependency. Other tools, files
// outside the repository, files that are not manifests and calls the rule
// finds nothing in get no opinion. read supplies the current text of a
// manifest that a call changes.
func preToolRun(s *settings, read consent.ReadFunc) pretool.Run {
	return func(_ context.Context, env common.Env, e pretool.Event) (*pretool.Result, error) {
		return ask(s, func(r *rule) (string, error) { return r.addition(read, env.Root(), e) })
	}
}

// ask returns the Ask result that words what judge finds in the rule of s, or
// nil when it finds nothing. A rule that s cannot compile is the hook's error,
// so the guard never runs on a rule that quietly matches nothing.
func ask(s *settings, judge func(*rule) (string, error)) (*pretool.Result, error) {
	r, err := newRule(s)
	if err != nil {
		return nil, err
	}
	why, err := judge(r)
	if why == "" || err != nil {
		return nil, err
	}
	return pretool.Ask(consent.Reason(fmt.Sprintf("Dependency guard: %s. A new dependency needs the user's approval.", why), s.Cite)), nil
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
