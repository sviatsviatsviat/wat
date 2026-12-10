package exemptions

import (
	"context"
	"fmt"
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// hooks returns the hooks of the exemptions module, in the order wat runs
// them: the PreTool hook, then the Stop and SubagentStop hooks. They share
// the module's settings s, its [hooks] table.
func hooks(s *settings) []common.Hook {
	return []common.Hook{
		pretool.Hook{Run: preToolRun(s, consent.ReadFile)},
		stop.Hook{Run: stopRun(s, consent.Git)},
		subagentstop.Hook{Run: stopRun(s, consent.Git)},
	}
}

// preToolRun returns the Run of the PreTool hook: it asks the user before an
// Edit or Write that suppresses or weakens a check. Other tools, files outside
// the repository and calls the rule finds nothing in get no opinion. read
// supplies the current text of a file that a call replaces. A rule that s
// cannot compile is the hook's error, so the guard never runs on a rule that
// quietly matches nothing.
func preToolRun(s *settings, read consent.ReadFunc) pretool.Run {
	return func(_ context.Context, env common.Env, e pretool.Event) (*pretool.Result, error) {
		r, err := newRule(s)
		if err != nil || r.empty() {
			return nil, err
		}
		call, err := consent.CallOf(read, env.Root(), e)
		if err != nil || call == nil || call.Tool == tools.ToolBash {
			return nil, err
		}
		why := r.suppression(call.Path, call.Removed, call.Added)
		if why == "" {
			return nil, nil
		}
		return pretool.Ask(consent.Reason(fmt.Sprintf("Exemption guard: %s. Suppressing or weakening a check needs the user's consent.", why), s.Cite)), nil
	}
}

// stopRun returns the Run of the Stop and SubagentStop hooks: before an agent
// finishes, it reports once each suppression or weakening that the branch made
// since it left its base. newRepo opens the git repository at a root.
func stopRun(s *settings, newRepo func(root string) consent.Repo) stop.Run {
	return consent.StopRun(newRepo, func() (*consent.Scan, error) {
		r, err := newRule(s)
		if err != nil || r.empty() {
			return nil, err
		}
		return &consent.Scan{
			Module:   moduleName,
			Header:   fmt.Sprintf("Exemption check: since %s, this branch has changes that need the user's consent:", s.Base),
			Base:     s.Base,
			Cite:     s.Cite,
			Findings: r.findings,
		}, nil
	})
}

// moduleName names the module, and so the state file of its Stop scan.
const moduleName = "exemptions"

// newRule compiles s, whose patterns the checks of its Bind accepted when
// setting.Read loaded it. It fails for a pattern that is not RE2, so settings
// that were not read through Bind are an error, not a rule that quietly
// matches nothing.
func newRule(s *settings) (*rule, error) {
	r := &rule{code: s.Code, ignoreFiles: s.IgnoreFiles}
	var err error
	for _, set := range []struct {
		patterns []string
		into     *[]*regexp.Regexp
	}{{s.Inline, &r.inline}, {s.Weakening, &r.weakening}, {s.SkipLists, &r.skipLists}} {
		if *set.into, err = consent.CompileAll(set.patterns); err != nil {
			return nil, err
		}
	}
	for _, c := range s.Config {
		cr := configRule{glob: c.Glob, lines: c.Compare == compareLines}
		if c.Protect != "" {
			if cr.protect, err = regexp.Compile(c.Protect); err != nil {
				return nil, fmt.Errorf("protect %q: %w", c.Protect, err)
			}
		}
		r.config = append(r.config, cr)
	}
	return r, nil
}

// configRule is a compiled configEntry.
type configRule struct {
	glob string
	// lines compares trimmed lines, not quoted values.
	lines bool
	// protect is nil when every removed value counts.
	protect *regexp.Regexp
}
