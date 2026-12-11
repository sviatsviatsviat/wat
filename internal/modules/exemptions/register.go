package exemptions

import (
	"context"
	"fmt"
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// Register adds the module's hooks to r, with the settings that cfg holds for
// the module, enabled by default.
func Register(r *modules.Registry, cfg settings.Config) {
	s := defaultSettings()
	cfg.BindSettings(moduleName, &s)
	if !s.Enabled {
		return
	}
	r.AddHook(moduleName, pretool.Hook{Run: preToolRun(&s.Hooks, consent.ReadFile)})
	onStop, onSubagentStop := consent.StopHooks(stopRun(&s.Hooks, consent.Git))
	r.AddHook(moduleName, onStop)
	r.AddHook(moduleName, onSubagentStop)
}

// preToolRun returns the Run of the PreTool hook: it asks the user before an
// Edit or Write that suppresses or weakens a check. Other tools, files outside
// the repository and calls the rule finds nothing in get no opinion. read
// supplies the current text of a file that a call replaces. A rule that s
// cannot compile is the hook's error, so the guard never runs on a rule that
// quietly matches nothing.
func preToolRun(s *hookSettings, read consent.ReadFunc) pretool.Run {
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
func stopRun(s *hookSettings, newRepo func(root string) consent.Repo) stop.Run {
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

// newRule compiles s, whose patterns its Validate accepted when the
// configuration loaded it. It fails for a pattern that is not RE2, so settings
// that were not validated are an error, not a rule that quietly matches
// nothing.
func newRule(s *hookSettings) (*rule, error) {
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

// defaultHookSettings returns the settings of a repository that configures
// nothing: the defaults protect wat's own configuration and nothing else.
func defaultHookSettings() hookSettings {
	return hookSettings{
		Base:        "main",
		Code:        []string{},
		Inline:      []string{},
		IgnoreFiles: []string{},
		Weakening:   []string{`"enabled"\s*:\s*false`},
		SkipLists:   []string{},
		Config: []configEntry{
			{Glob: ".wat.json", Compare: compareLines},
			{Glob: ".claude/settings.json", Protect: protectWat},
			{Glob: ".github/hooks/wat.json", Protect: protectWat},
			{Glob: ".cursor/hooks.json", Protect: protectWat},
		},
	}
}

// protectWat is the protect pattern of the entries for the hook commands that
// wat install writes. It is the part of "<wat> hook --agent ..." that holds
// for every spelling of the program, including a quoted Windows path, which
// the JSON stores escaped.
const protectWat = "hook --agent "

// defaultSettings returns the settings of a repository that configures
// nothing: the module is enabled.
func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, Hooks: defaultHookSettings()}
}
