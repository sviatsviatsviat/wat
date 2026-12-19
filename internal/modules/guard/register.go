package guard

import (
	"context"
	"fmt"
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"

	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// Register adds the module's hooks to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r *composition.Registry) {
	s, m := r.Module(moduleName, defaultSettings(), (*moduleSettings).Validate)
	m.AddHook(consent.GuardHooks(preToolRun(&s.Hooks, consent.ReadFile, consent.Git), stopRun(&s.Hooks, consent.Git))...)
	m.AddHook(portable.NewPostToolHook(postToolRun(&s.Hooks, consent.Git)))
}

func preToolRun(s *hookSettings, read consent.ReadFunc, newRepo func(root string) consent.Repo) portable.PreToolRun {
	return func(ctx context.Context, env hooks.Env, e portable.PreToolEvent) (*portable.PreToolResult, error) {
		r, err := newRule(s)
		if err != nil || r.empty() {
			return nil, err
		}
		call, err := consent.CallOf(ctx, read, env, e)
		if err != nil || call == nil {
			return nil, err
		}
		if call.Tool == portable.ToolBash {
			return commitGate(ctx, env, r, s.Cite, newRepo, call.Command)
		}
		why := r.suppression(call.Path, call.Removed, call.Added)
		if why == "" {
			return nil, nil
		}
		return portable.Ask(consent.Reason(fmt.Sprintf("Guard: %s. Suppressing or weakening a check needs the user's consent.", why), s.Cite)), nil
	}
}

const (
	moduleName = "guard"
	headRev    = "HEAD"
)

func newRule(s *hookSettings) (*rule, error) {
	r := &rule{code: s.Code, protected: s.Protected}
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

func defaultHookSettings() hookSettings {
	// wat ships no language patterns; the defaults protect only its own
	// configuration and hook entries.
	return hookSettings{
		Code:      []string{},
		Inline:    []string{},
		Protected: []string{},
		Weakening: []string{`"enabled"\s*:\s*false`},
		SkipLists: []string{},
		Config: []configEntry{
			{Glob: ".wat.json", Compare: compareLines},
			{Glob: ".claude/settings.json", Protect: protectWat},
			{Glob: ".github/hooks/wat.json", Protect: protectWat},
			{Glob: ".cursor/hooks.json", Protect: protectWat},
		},
	}
}

const protectWat = "hook --agent "

func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, Hooks: defaultHookSettings()}
}

func stopRun(s *hookSettings, newRepo func(root string) consent.Repo) portable.StopRun {
	return consent.StopRun(newRepo, func() (*consent.Scan, error) { return scanOf(s, moduleName) })
}

const postToolRecord = moduleName + "-posttool"

func postToolRun(s *hookSettings, newRepo func(root string) consent.Repo) portable.PostToolRun {
	return func(ctx context.Context, env hooks.Env, e portable.PostToolEvent) (*portable.PostToolResult, error) {
		// A shell command can change a file in ways its command line does not
		// show, so only Bash is scanned: no PreTool hook can judge it.
		if e.Tool == nil || e.Tool.Name != portable.ToolBash {
			return nil, nil
		}
		// PostTool only informs, so it keeps its own record and Stop still blocks.
		scan, err := scanOf(s, postToolRecord)
		if err != nil || scan == nil {
			return nil, err
		}
		text, err := scan.FollowUp(ctx, newRepo(env.Root))
		if err != nil || text == "" {
			return nil, err
		}
		return portable.Inform(text), nil
	}
}

func scanOf(s *hookSettings, record string) (*consent.Scan, error) {
	r, err := newRule(s)
	if err != nil || r.empty() {
		return nil, err
	}
	return &consent.Scan{
		Record:   record,
		Header:   "Guard check: the work tree has uncommitted changes that need the user's consent:",
		Base:     headRev,
		NoBase:   "the guard module compares with HEAD, but the repository has no commit",
		Cite:     s.Cite,
		Findings: r.findings,
	}, nil
}
