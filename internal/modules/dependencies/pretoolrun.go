package dependencies

import (
	"context"
	"fmt"
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

func preToolRun(s *hookSettings, read consent.ReadFunc) pretool.Run {
	return func(_ context.Context, env common.Env, e pretool.Event) (*pretool.Result, error) {
		return ask(s, func(r *rule) (string, error) { return r.addition(read, env.Root(), e) })
	}
}

func ask(s *hookSettings, judge func(*rule) (string, error)) (*pretool.Result, error) {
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

func newRule(s *hookSettings) (*rule, error) {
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
